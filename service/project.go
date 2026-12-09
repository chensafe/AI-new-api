package service

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relaykit/dto"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	projectTitleMaxRunes   = 160
	projectSummaryMaxRunes = 500
	projectMemberMaxRunes  = 80
	projectStudentMaxRunes = 64
	projectURLMaxBytes     = 1024
	projectMembersMaxCount = 20
	projectImagesMaxCount  = 8
)

var (
	ErrProjectTitleRequired             = errors.New("project title is required")
	ErrProjectTitleTooLong              = errors.New("project title is too long")
	ErrProjectSummaryRequired           = errors.New("project summary is required")
	ErrProjectSummaryTooLong            = errors.New("project summary is too long")
	ErrProjectInvalidURL                = errors.New("project url must use http or https")
	ErrProjectInvalidPublicationStatus  = errors.New("invalid project publication status")
	ErrProjectInvalidDevelopmentStatus  = errors.New("invalid project development status")
	ErrProjectCategoryInvalidID         = errors.New("invalid project category id")
	ErrProjectCategoryNotFound          = errors.New("project category not found")
	ErrProjectCategoryUnavailable       = errors.New("project category is unavailable")
	ErrProjectMemberNameRequired        = errors.New("project member name is required")
	ErrProjectMemberNameTooLong         = errors.New("project member name is too long")
	ErrProjectMemberRoleRequired        = errors.New("project member role is required")
	ErrProjectMemberRoleTooLong         = errors.New("project member role is too long")
	ErrProjectMemberStudentTooLong      = errors.New("project member student id is too long")
	ErrProjectMemberUserNotFound        = errors.New("project member user not found")
	ErrProjectMemberLinkedUserForbidden = errors.New("project members may only link the project owner")
	ErrProjectMemberStudentIdAmbiguous  = errors.New("project member student id matches multiple users")
	ErrProjectTooManyMembers            = errors.New("project has too many members")
	ErrProjectImageURLRequired          = errors.New("project image url is required")
	ErrProjectTooManyImages             = errors.New("project has too many images")
	ErrProjectListEntryContainsComma    = errors.New("project list entry contains a comma")
	ErrProjectForbidden                 = errors.New("project operation forbidden")
	ErrProjectInvitationNotFound        = errors.New("project invitation not found")
	ErrProjectInvitationNotPending      = errors.New("project invitation is not pending")
)

type ProjectMemberInput struct {
	UserId     int
	Name       string
	StudentId  string
	Role       string
	AvatarUrl  string
	ProfileUrl string
	SortOrder  int
}

type ProjectImageInput struct {
	Url       string
	SortOrder int
}

type ProjectMutationInput struct {
	CategoryId        int
	Title             string
	Summary           string
	Description       string
	ContributionGuide string
	CoverImageUrl     string
	RepositoryUrl     string
	DemoUrl           string
	DocsUrl           string
	ContactUrl        string
	TechStack         []string
	Tags              []string
	RecruitingRoles   []string
	PublicationStatus model.ProjectPublicationStatus
	DevelopmentStatus model.ProjectDevelopmentStatus
	Members           []ProjectMemberInput
	Images            []ProjectImageInput
}

type ProjectUpdateInput struct {
	CategoryId        *int
	Title             *string
	Summary           *string
	Description       *string
	ContributionGuide *string
	CoverImageUrl     *string
	RepositoryUrl     *string
	DemoUrl           *string
	DocsUrl           *string
	ContactUrl        *string
	TechStack         *[]string
	Tags              *[]string
	RecruitingRoles   *[]string
	PublicationStatus *model.ProjectPublicationStatus
	DevelopmentStatus *model.ProjectDevelopmentStatus
	Members           *[]ProjectMemberInput
	Images            *[]ProjectImageInput
}

func CreateProject(ownerID int, input ProjectMutationInput) (*model.Project, error) {
	var project model.Project
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		if err := normalizeProjectMutationInput(tx, &input, nil); err != nil {
			return err
		}
		members, err := buildProjectMembers(tx, ownerID, input.Members, nil)
		if err != nil {
			return err
		}
		images, err := buildProjectImages(input.Images)
		if err != nil {
			return err
		}
		if err := markProjectImageReferencesAttached(
			tx,
			projectImageReferencesFromProject(&model.Project{CoverImageUrl: input.CoverImageUrl}, members, images),
		); err != nil {
			return err
		}

		project = projectModelFromMutation(ownerID, input)
		if err := tx.Omit(clause.Associations).Create(&project).Error; err != nil {
			return err
		}
		if err := createProjectRelations(tx, project.Id, members, images); err != nil {
			return err
		}
		return loadProjectMutationResult(tx, project.Id, &project)
	})
	if err != nil {
		return nil, err
	}
	notifyProjectMemberInvitations(&project, nil)
	return &project, nil
}

func UpdateProject(projectID, actorID, actorRole int, patch ProjectUpdateInput) (*model.Project, error) {
	var project model.Project
	var projectImageDeletes []model.ProjectImageUpload
	previousPendingUserIDs := make(map[int]struct{})
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		if err := model.LockProjectForUpdate(tx).First(&project, projectID).Error; err != nil {
			return err
		}
		if !canManageProject(actorID, actorRole, project.OwnerId) {
			return ErrProjectForbidden
		}
		var currentMembers []model.ProjectMember
		if err := tx.Where("project_id = ?", project.Id).Find(&currentMembers).Error; err != nil {
			return err
		}
		for _, member := range currentMembers {
			if member.Status == model.ProjectMemberStatusPending && member.UserId > 0 {
				previousPendingUserIDs[member.UserId] = struct{}{}
			}
		}
		var currentImages []model.ProjectImage
		if err := tx.Where("project_id = ?", project.Id).Find(&currentImages).Error; err != nil {
			return err
		}
		referencesChanged := patch.CoverImageUrl != nil || patch.Members != nil || patch.Images != nil
		var oldReferences []string
		if referencesChanged {
			oldReferences = projectImageReferencesFromProject(&project, currentMembers, currentImages)
		}
		if patch.CategoryId != nil && *patch.CategoryId <= 0 {
			return ErrProjectCategoryInvalidID
		}
		input := projectMutationInputFromModel(&project)
		applyProjectUpdateInput(&input, patch)
		if err := normalizeProjectMutationInput(tx, &input, &project); err != nil {
			return err
		}
		var members []model.ProjectMember
		var err error
		if patch.Members != nil {
			members, err = buildProjectMembers(
				tx,
				project.OwnerId,
				*patch.Members,
				currentMembers,
			)
			if err != nil {
				return err
			}
		}
		finalMembers := currentMembers
		if patch.Members != nil {
			finalMembers = members
		}
		finalImages := currentImages
		if patch.Images != nil {
			finalImages, err = buildProjectImages(*patch.Images)
			if err != nil {
				return err
			}
		}
		if referencesChanged {
			if err := markProjectImageReferencesAttached(
				tx,
				projectImageReferencesFromProject(
					&model.Project{CoverImageUrl: input.CoverImageUrl},
					finalMembers,
					finalImages,
				),
			); err != nil {
				return err
			}
		}

		applyProjectMutation(&project, input)
		if err := tx.Omit(clause.Associations).Save(&project).Error; err != nil {
			return err
		}
		if patch.Members != nil {
			if err := replaceProjectMembers(tx, project.Id, members); err != nil {
				return err
			}
		}
		if patch.Images != nil {
			if err := replaceProjectImages(tx, project.Id, finalImages); err != nil {
				return err
			}
		}
		if referencesChanged {
			projectImageDeletes, err = markProjectImageReferencesDeleting(tx, oldReferences)
			if err != nil {
				return err
			}
		}
		return loadProjectMutationResult(tx, project.Id, &project)
	})
	if err != nil {
		return nil, err
	}
	notifyProjectMemberInvitations(&project, previousPendingUserIDs)
	deleteProjectImageUploads(projectImageDeletes)
	return &project, nil
}

func DeleteProject(projectID, actorID, actorRole int) (*model.Project, error) {
	var project model.Project
	var projectImageDeletes []model.ProjectImageUpload
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		if err := model.LockProjectForUpdate(tx).First(&project, projectID).Error; err != nil {
			return err
		}
		if !canManageProject(actorID, actorRole, project.OwnerId) {
			return ErrProjectForbidden
		}
		var projectMembers []model.ProjectMember
		if err := tx.Where("project_id = ?", projectID).Find(&projectMembers).Error; err != nil {
			return err
		}
		var projectImages []model.ProjectImage
		if err := tx.Where("project_id = ?", projectID).Find(&projectImages).Error; err != nil {
			return err
		}
		removedReferences := projectImageReferencesFromProject(&project, projectMembers, projectImages)
		if err := tx.Unscoped().Where("project_id = ?", projectID).Delete(&model.ProjectMember{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("project_id = ?", projectID).Delete(&model.ProjectImage{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("project_id = ?", projectID).Delete(&model.ProjectLike{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&project).Error; err != nil {
			return err
		}
		removedUploads, err := markProjectImageReferencesDeleting(tx, removedReferences)
		if err != nil {
			return err
		}
		projectImageDeletes = removedUploads
		return nil
	})
	if err != nil {
		return nil, err
	}
	deleteProjectImageUploads(projectImageDeletes)
	return &project, nil
}

func GetManagedProject(projectID, actorID, actorRole int) (*model.Project, error) {
	project, err := model.GetProjectByIdIncludingPending(projectID)
	if err != nil {
		return nil, err
	}
	if !canManageProject(actorID, actorRole, project.OwnerId) {
		return nil, ErrProjectForbidden
	}
	return project, nil
}

func ListOwnedProjects(ownerID, page, pageSize int) ([]model.Project, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = common.ItemsPerPage
	}
	if pageSize > 100 {
		pageSize = 100
	}

	query := model.DB.Model(&model.Project{}).Where("owner_id = ?", ownerID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var projects []model.Project
	err := query.
		Preload("Owner", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "display_name")
		}).
		Preload("Category").
		Preload("Members", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Order("updated_at DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&projects).Error
	if err != nil {
		return nil, 0, err
	}
	return projects, total, nil
}

func ListProjectInvitations(userID int) ([]model.ProjectInvitation, error) {
	invitations := make([]model.ProjectInvitation, 0)
	memberTable := model.DB.NamingStrategy.TableName("ProjectMember")
	projectTable := model.DB.NamingStrategy.TableName("Project")
	userTable := model.DB.NamingStrategy.TableName("User")
	err := model.DB.
		Table(memberTable+" AS invitation_members").
		Select(
			"invitation_members.id, invitation_members.project_id, "+
				"projects.title AS project_title, projects.summary AS project_summary, "+
				"projects.owner_id, COALESCE(NULLIF(users.display_name, ''), users.username) AS owner_name, "+
				"invitation_members.role, invitation_members.created_at",
		).
		Joins(
			"JOIN "+projectTable+" AS projects ON projects.id = invitation_members.project_id "+
				"AND projects.deleted_at IS NULL",
		).
		Joins("JOIN "+userTable+" AS users ON users.id = projects.owner_id").
		Where(
			"invitation_members.user_id = ? AND invitation_members.status = ? "+
				"AND invitation_members.deleted_at IS NULL",
			userID,
			model.ProjectMemberStatusPending,
		).
		Order("invitation_members.created_at DESC, invitation_members.id DESC").
		Scan(&invitations).Error
	if err != nil {
		return nil, err
	}
	return invitations, nil
}

func AcceptProjectInvitation(invitationID, userID int) error {
	return model.DB.Transaction(func(tx *gorm.DB) error {
		var member model.ProjectMember
		err := tx.
			Where("id = ? AND user_id = ?", invitationID, userID).
			First(&member).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProjectInvitationNotFound
		}
		if err != nil {
			return err
		}
		var project model.Project
		if err := model.LockProjectForUpdate(tx).
			Select("id").
			First(&project, member.ProjectId).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProjectInvitationNotFound
			}
			return err
		}
		if err := model.LockProjectMemberForUpdate(tx).
			Where("id = ? AND user_id = ?", invitationID, userID).
			First(&member).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProjectInvitationNotFound
			}
			return err
		}
		if member.Status != model.ProjectMemberStatusPending {
			return ErrProjectInvitationNotPending
		}
		return tx.Model(&model.ProjectMember{}).
			Where("id = ? AND status = ?", member.Id, model.ProjectMemberStatusPending).
			Update("status", model.ProjectMemberStatusAccepted).Error
	})
}

func DeclineProjectInvitation(invitationID, userID int) error {
	return model.DB.Transaction(func(tx *gorm.DB) error {
		var member model.ProjectMember
		err := tx.
			Where("id = ? AND user_id = ?", invitationID, userID).
			First(&member).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProjectInvitationNotFound
		}
		if err != nil {
			return err
		}
		var project model.Project
		if err := model.LockProjectForUpdate(tx).
			Select("id").
			First(&project, member.ProjectId).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProjectInvitationNotFound
			}
			return err
		}
		if err := model.LockProjectMemberForUpdate(tx).
			Where("id = ? AND user_id = ?", invitationID, userID).
			First(&member).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProjectInvitationNotFound
			}
			return err
		}
		if member.Status != model.ProjectMemberStatusPending {
			return ErrProjectInvitationNotPending
		}
		return tx.Delete(&member).Error
	})
}

func normalizeProjectMutationInput(tx *gorm.DB, input *ProjectMutationInput, existing *model.Project) error {
	input.Title = strings.TrimSpace(input.Title)
	input.Summary = strings.TrimSpace(input.Summary)
	input.Description = strings.TrimSpace(input.Description)
	input.ContributionGuide = strings.TrimSpace(input.ContributionGuide)
	input.CoverImageUrl = strings.TrimSpace(input.CoverImageUrl)
	input.RepositoryUrl = strings.TrimSpace(input.RepositoryUrl)
	input.DemoUrl = strings.TrimSpace(input.DemoUrl)
	input.DocsUrl = strings.TrimSpace(input.DocsUrl)
	input.ContactUrl = strings.TrimSpace(input.ContactUrl)

	if input.Title == "" {
		return ErrProjectTitleRequired
	}
	if utf8.RuneCountInString(input.Title) > projectTitleMaxRunes {
		return ErrProjectTitleTooLong
	}
	if input.Summary == "" {
		return ErrProjectSummaryRequired
	}
	if utf8.RuneCountInString(input.Summary) > projectSummaryMaxRunes {
		return ErrProjectSummaryTooLong
	}
	for _, value := range []string{
		input.RepositoryUrl,
		input.DemoUrl,
		input.DocsUrl,
		input.ContactUrl,
	} {
		if !validProjectExternalURL(value) {
			return ErrProjectInvalidURL
		}
	}
	for _, value := range []string{
		input.CoverImageUrl,
	} {
		if !validProjectAssetURL(value) {
			return ErrProjectInvalidURL
		}
	}

	var err error
	input.TechStack, err = normalizeProjectList(input.TechStack)
	if err != nil {
		return err
	}
	input.Tags, err = normalizeProjectList(input.Tags)
	if err != nil {
		return err
	}
	input.RecruitingRoles, err = normalizeProjectList(input.RecruitingRoles)
	if err != nil {
		return err
	}
	if input.TechStack == nil && existing != nil {
		input.TechStack = stringsToProjectList(existing.TechStack)
	}
	if input.Tags == nil && existing != nil {
		input.Tags = stringsToProjectList(existing.Tags)
	}
	if input.RecruitingRoles == nil && existing != nil {
		input.RecruitingRoles = stringsToProjectList(existing.RecruitingRoles)
	}

	if input.PublicationStatus == "" {
		if existing != nil {
			input.PublicationStatus = existing.PublicationStatus
		} else {
			input.PublicationStatus = model.ProjectPublicationStatusDraft
		}
	}
	switch input.PublicationStatus {
	case model.ProjectPublicationStatusDraft,
		model.ProjectPublicationStatusPublished,
		model.ProjectPublicationStatusUnlisted:
	default:
		return ErrProjectInvalidPublicationStatus
	}

	if input.DevelopmentStatus == "" {
		if existing != nil {
			input.DevelopmentStatus = existing.DevelopmentStatus
		} else {
			input.DevelopmentStatus = model.ProjectDevelopmentStatusDeveloping
		}
	}
	switch input.DevelopmentStatus {
	case model.ProjectDevelopmentStatusRecruiting,
		model.ProjectDevelopmentStatusDeveloping,
		model.ProjectDevelopmentStatusMaintained,
		model.ProjectDevelopmentStatusArchived:
	default:
		return ErrProjectInvalidDevelopmentStatus
	}

	if input.CategoryId <= 0 {
		if existing == nil {
			return ErrProjectCategoryInvalidID
		}
		input.CategoryId = existing.CategoryId
	}
	// A disabled category cannot receive new projects. Existing projects may
	// keep their current disabled category, but moving to another category must
	// select one that is enabled.
	if existing == nil || input.CategoryId != existing.CategoryId {
		var category model.ProjectCategory
		if err := model.LockProjectCategoryForUpdate(tx).First(&category, input.CategoryId).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProjectCategoryNotFound
			}
			return err
		}
		if !category.Enabled {
			return ErrProjectCategoryUnavailable
		}
	}
	return nil
}

func validProjectExternalURL(value string) bool {
	if value == "" {
		return true
	}
	if len([]byte(value)) > projectURLMaxBytes {
		return false
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(parsed.Scheme)
	return (scheme == "http" || scheme == "https") && parsed.Host != ""
}

func validProjectAssetURL(value string) bool {
	if value == "" {
		return true
	}
	if len([]byte(value)) > projectURLMaxBytes || strings.ContainsAny(value, " \t\r\n") {
		return false
	}
	if strings.HasPrefix(value, "/") {
		return !strings.HasPrefix(value, "//")
	}
	return validProjectExternalURL(value)
}

func normalizeProjectList(values []string) ([]string, error) {
	if values == nil {
		return nil, nil
	}
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if strings.Contains(value, ",") {
			return nil, ErrProjectListEntryContainsComma
		}
		value = strings.Join(strings.Fields(value), " ")
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result, nil
}

func stringsToProjectList(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	return strings.Split(value, ",")
}

func buildProjectMembers(
	tx *gorm.DB,
	ownerID int,
	inputs []ProjectMemberInput,
	existingMembers []model.ProjectMember,
) ([]model.ProjectMember, error) {
	if len(inputs) > projectMembersMaxCount {
		return nil, ErrProjectTooManyMembers
	}

	existingStatusByUserID := make(map[int]model.ProjectMemberStatus, len(existingMembers))
	for _, member := range existingMembers {
		if member.UserId <= 0 {
			continue
		}
		status := member.Status
		if status != model.ProjectMemberStatusPending {
			status = model.ProjectMemberStatusAccepted
		}
		existingStatusByUserID[member.UserId] = status
	}

	seenUserIDs := make(map[int]struct{}, len(inputs))
	studentIDs := make(map[string]struct{}, len(inputs))
	for i := range inputs {
		input := &inputs[i]
		if input.UserId < 0 {
			return nil, ErrProjectMemberLinkedUserForbidden
		}
		if input.UserId > 0 && input.UserId != ownerID {
			if _, exists := existingStatusByUserID[input.UserId]; !exists {
				input.UserId = 0
			}
		}
		if input.UserId > 0 {
			seenUserIDs[input.UserId] = struct{}{}
		}
		input.StudentId = strings.TrimSpace(input.StudentId)
		if input.StudentId != "" {
			studentIDs[input.StudentId] = struct{}{}
		}
	}

	usersByID := make(map[int]model.User, len(seenUserIDs))
	if len(seenUserIDs) > 0 {
		userIDs := make([]int, 0, len(seenUserIDs))
		for userID := range seenUserIDs {
			userIDs = append(userIDs, userID)
		}
		var users []model.User
		if err := tx.Select("id", "username", "display_name", "student_id").
			Where("id IN ?", userIDs).
			Find(&users).Error; err != nil {
			return nil, err
		}
		for _, user := range users {
			usersByID[user.Id] = user
		}
		if len(usersByID) != len(seenUserIDs) {
			return nil, ErrProjectMemberUserNotFound
		}
	}

	usersByStudentID := make(map[string][]model.User, len(studentIDs))
	if len(studentIDs) > 0 {
		studentIDValues := make([]string, 0, len(studentIDs))
		for studentID := range studentIDs {
			studentIDValues = append(studentIDValues, studentID)
		}
		var users []model.User
		if err := tx.Select("id", "username", "display_name", "student_id").
			Where("student_id IN ?", studentIDValues).
			Find(&users).Error; err != nil {
			return nil, err
		}
		for _, user := range users {
			studentID := strings.TrimSpace(user.StudentId)
			usersByStudentID[studentID] = append(usersByStudentID[studentID], user)
		}
	}

	members := make([]model.ProjectMember, 0, len(inputs))
	for i := range inputs {
		input := inputs[i]
		user, matched := usersByID[input.UserId]
		if !matched && input.StudentId != "" {
			candidates := usersByStudentID[input.StudentId]
			if len(candidates) > 1 {
				return nil, ErrProjectMemberStudentIdAmbiguous
			}
			if len(candidates) == 1 {
				user = candidates[0]
				matched = true
			}
		}
		status := model.ProjectMemberStatusAccepted
		if matched {
			input.Name = user.DisplayName
			if strings.TrimSpace(input.Name) == "" {
				input.Name = user.Username
			}
			input.StudentId = user.StudentId
			if strings.TrimSpace(input.StudentId) == "" {
				input.StudentId = user.Username
			}
			input.UserId = user.Id
			if user.Id != ownerID {
				status = model.ProjectMemberStatusPending
				if existingStatusByUserID[user.Id] == model.ProjectMemberStatusAccepted {
					status = model.ProjectMemberStatusAccepted
				}
			}
		} else {
			input.UserId = 0
		}

		input.Name = strings.TrimSpace(input.Name)
		input.StudentId = strings.TrimSpace(input.StudentId)
		input.Role = strings.TrimSpace(input.Role)
		input.AvatarUrl = strings.TrimSpace(input.AvatarUrl)
		input.ProfileUrl = strings.TrimSpace(input.ProfileUrl)
		if input.Name == "" {
			return nil, ErrProjectMemberNameRequired
		}
		if utf8.RuneCountInString(input.Name) > projectMemberMaxRunes {
			return nil, ErrProjectMemberNameTooLong
		}
		if input.Role == "" {
			return nil, ErrProjectMemberRoleRequired
		}
		if utf8.RuneCountInString(input.Role) > projectMemberMaxRunes {
			return nil, ErrProjectMemberRoleTooLong
		}
		if utf8.RuneCountInString(input.StudentId) > projectStudentMaxRunes {
			return nil, ErrProjectMemberStudentTooLong
		}
		if !validProjectAssetURL(input.AvatarUrl) || !validProjectExternalURL(input.ProfileUrl) {
			return nil, ErrProjectInvalidURL
		}
		if input.SortOrder <= 0 {
			input.SortOrder = i + 1
		}
		members = append(members, model.ProjectMember{
			UserId:     input.UserId,
			Status:     status,
			Name:       input.Name,
			StudentId:  input.StudentId,
			Role:       input.Role,
			AvatarUrl:  input.AvatarUrl,
			ProfileUrl: input.ProfileUrl,
			SortOrder:  input.SortOrder,
		})
	}
	return members, nil
}

func notifyProjectMemberInvitations(project *model.Project, previousPendingUserIDs map[int]struct{}) {
	for _, member := range project.Members {
		if member.Status != model.ProjectMemberStatusPending ||
			member.UserId <= 0 ||
			member.UserId == project.OwnerId {
			continue
		}
		if _, exists := previousPendingUserIDs[member.UserId]; exists {
			continue
		}
		var user model.User
		if err := model.DB.Select("id", "email", "setting").First(&user, member.UserId).Error; err != nil {
			common.SysLog(common.LogText(
				"failed to load project invitation recipient %d: %s",
				member.UserId,
				err.Error(),
			))
			continue
		}
		content := fmt.Sprintf(
			"%s invited you to join %s as %s. Sign in to the project square notification center to accept or decline.",
			project.Owner.DisplayName,
			project.Title,
			member.Role,
		)
		if err := NotifyUser(
			user.Id,
			user.Email,
			user.GetSetting(),
			dto.NewNotify("project_invitation", "Project invitation", content, nil),
		); err != nil {
			common.SysLog(common.LogText(
				"failed to send project invitation to user %d: %s",
				user.Id,
				err.Error(),
			))
		}
	}
}

func buildProjectImages(inputs []ProjectImageInput) ([]model.ProjectImage, error) {
	if len(inputs) > projectImagesMaxCount {
		return nil, ErrProjectTooManyImages
	}
	images := make([]model.ProjectImage, 0, len(inputs))
	for i := range inputs {
		input := inputs[i]
		input.Url = strings.TrimSpace(input.Url)
		if input.Url == "" {
			return nil, ErrProjectImageURLRequired
		}
		if !validProjectAssetURL(input.Url) {
			return nil, ErrProjectInvalidURL
		}
		if input.SortOrder <= 0 {
			input.SortOrder = i + 1
		}
		images = append(images, model.ProjectImage{
			Url:       input.Url,
			SortOrder: input.SortOrder,
		})
	}
	return images, nil
}

func projectModelFromMutation(ownerID int, input ProjectMutationInput) model.Project {
	project := model.Project{OwnerId: ownerID}
	applyProjectMutation(&project, input)
	return project
}

func projectMutationInputFromModel(project *model.Project) ProjectMutationInput {
	return ProjectMutationInput{
		CategoryId:        project.CategoryId,
		Title:             project.Title,
		Summary:           project.Summary,
		Description:       project.Description,
		ContributionGuide: project.ContributionGuide,
		CoverImageUrl:     project.CoverImageUrl,
		RepositoryUrl:     project.RepositoryUrl,
		DemoUrl:           project.DemoUrl,
		DocsUrl:           project.DocsUrl,
		ContactUrl:        project.ContactUrl,
		TechStack:         stringsToProjectList(project.TechStack),
		Tags:              stringsToProjectList(project.Tags),
		RecruitingRoles:   stringsToProjectList(project.RecruitingRoles),
		PublicationStatus: project.PublicationStatus,
		DevelopmentStatus: project.DevelopmentStatus,
	}
}

func applyProjectUpdateInput(input *ProjectMutationInput, patch ProjectUpdateInput) {
	if patch.CategoryId != nil {
		input.CategoryId = *patch.CategoryId
	}
	if patch.Title != nil {
		input.Title = *patch.Title
	}
	if patch.Summary != nil {
		input.Summary = *patch.Summary
	}
	if patch.Description != nil {
		input.Description = *patch.Description
	}
	if patch.ContributionGuide != nil {
		input.ContributionGuide = *patch.ContributionGuide
	}
	if patch.CoverImageUrl != nil {
		input.CoverImageUrl = *patch.CoverImageUrl
	}
	if patch.RepositoryUrl != nil {
		input.RepositoryUrl = *patch.RepositoryUrl
	}
	if patch.DemoUrl != nil {
		input.DemoUrl = *patch.DemoUrl
	}
	if patch.DocsUrl != nil {
		input.DocsUrl = *patch.DocsUrl
	}
	if patch.ContactUrl != nil {
		input.ContactUrl = *patch.ContactUrl
	}
	if patch.TechStack != nil {
		input.TechStack = *patch.TechStack
	}
	if patch.Tags != nil {
		input.Tags = *patch.Tags
	}
	if patch.RecruitingRoles != nil {
		input.RecruitingRoles = *patch.RecruitingRoles
	}
	if patch.PublicationStatus != nil {
		input.PublicationStatus = *patch.PublicationStatus
	}
	if patch.DevelopmentStatus != nil {
		input.DevelopmentStatus = *patch.DevelopmentStatus
	}
	if patch.Members != nil {
		input.Members = *patch.Members
	}
	if patch.Images != nil {
		input.Images = *patch.Images
	}
}

func applyProjectMutation(project *model.Project, input ProjectMutationInput) {
	project.CategoryId = input.CategoryId
	project.Title = input.Title
	project.Summary = input.Summary
	project.Description = input.Description
	project.ContributionGuide = input.ContributionGuide
	project.CoverImageUrl = input.CoverImageUrl
	project.RepositoryUrl = input.RepositoryUrl
	project.DemoUrl = input.DemoUrl
	project.DocsUrl = input.DocsUrl
	project.ContactUrl = input.ContactUrl
	project.TechStack = strings.Join(input.TechStack, ", ")
	project.Tags = strings.Join(input.Tags, ", ")
	project.RecruitingRoles = strings.Join(input.RecruitingRoles, ", ")
	project.PublicationStatus = input.PublicationStatus
	project.DevelopmentStatus = input.DevelopmentStatus
}

func createProjectRelations(tx *gorm.DB, projectID int, members []model.ProjectMember, images []model.ProjectImage) error {
	for i := range members {
		members[i].ProjectId = projectID
	}
	for i := range images {
		images[i].ProjectId = projectID
	}
	if len(members) > 0 {
		if err := tx.Create(&members).Error; err != nil {
			return err
		}
	}
	if len(images) > 0 {
		if err := tx.Create(&images).Error; err != nil {
			return err
		}
	}
	return nil
}

func replaceProjectMembers(tx *gorm.DB, projectID int, members []model.ProjectMember) error {
	if err := tx.Unscoped().Where("project_id = ?", projectID).Delete(&model.ProjectMember{}).Error; err != nil {
		return err
	}
	return createProjectRelations(tx, projectID, members, nil)
}

func replaceProjectImages(tx *gorm.DB, projectID int, images []model.ProjectImage) error {
	if err := tx.Unscoped().Where("project_id = ?", projectID).Delete(&model.ProjectImage{}).Error; err != nil {
		return err
	}
	return createProjectRelations(tx, projectID, nil, images)
}

func loadProjectMutationResult(tx *gorm.DB, projectID int, project *model.Project) error {
	return tx.
		Preload("Owner", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "display_name")
		}).
		Preload("Category").
		Preload("Members", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		First(project, projectID).Error
}

func canManageProject(actorID, actorRole, ownerID int) bool {
	return actorID == ownerID || actorRole >= common.RoleAdminUser
}
