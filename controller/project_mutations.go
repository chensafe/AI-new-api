package controller

import (
	"errors"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	ProjectInvalidRequestMessage            = "Invalid project request"
	ProjectTitleRequiredMessage             = "Project title is required"
	ProjectTitleTooLongMessage              = "Project title is too long"
	ProjectSummaryRequiredMessage           = "Project summary is required"
	ProjectSummaryTooLongMessage            = "Project summary is too long"
	ProjectDescriptionTooLongMessage        = "Project description is too long"
	ProjectSearchTextTooLongMessage         = "Project search text is too long"
	ProjectTechStackKeyTooLongMessage       = "Project technology stack is too long"
	ProjectTagsKeyTooLongMessage            = "Project tags are too long"
	ProjectInvalidURLMessage                = "Project URLs must use http or https"
	ProjectInvalidPublicationStatusMessage  = "Invalid project publication status"
	ProjectInvalidDevelopmentStatusMessage  = "Invalid project development status"
	ProjectCategoryUnavailableMessage       = "Project category is unavailable"
	ProjectMemberNameRequiredMessage        = "Project member name is required"
	ProjectMemberNameTooLongMessage         = "Project member name is too long"
	ProjectMemberRoleRequiredMessage        = "Project member role is required"
	ProjectMemberRoleTooLongMessage         = "Project member role is too long"
	ProjectMemberStudentTooLongMessage      = "Project member student ID is too long"
	ProjectMemberUserNotFoundMessage        = "Project member user not found"
	ProjectMemberLinkedUserForbiddenMessage = "Project members may only link the project owner"
	ProjectMemberStudentIdAmbiguousMessage  = "Project member student ID matches multiple users"
	ProjectTooManyMembersMessage            = "A project can have at most 20 members"
	ProjectImageURLRequiredMessage          = "Project image URL is required"
	ProjectImageUnavailableMessage          = "Project image is unavailable"
	ProjectTooManyImagesMessage             = "A project can have at most 8 images"
	ProjectListEntryContainsCommaMessage    = "Project list entries must not contain commas"
	ProjectForbiddenMessage                 = "You do not have permission to modify this project"
	ProjectInvitationNotFoundMessage        = "Project invitation not found"
	ProjectInvitationNotPendingMessage      = "Project invitation is no longer pending"
)

type projectMutationMemberRequest struct {
	UserId     int    `json:"user_id"`
	Name       string `json:"name"`
	StudentId  string `json:"student_id"`
	Role       string `json:"role"`
	AvatarUrl  string `json:"avatar_url"`
	ProfileUrl string `json:"profile_url"`
	SortOrder  int    `json:"sort_order"`
}

type projectMutationImageRequest struct {
	Url       string `json:"url"`
	SortOrder int    `json:"sort_order"`
}

type projectMutationRequest struct {
	CategoryId        *int                            `json:"category_id"`
	Title             *string                         `json:"title"`
	Summary           *string                         `json:"summary"`
	Description       *string                         `json:"description"`
	ContributionGuide *string                         `json:"contribution_guide"`
	CoverImageUrl     *string                         `json:"cover_image_url"`
	RepositoryUrl     *string                         `json:"repository_url"`
	DemoUrl           *string                         `json:"demo_url"`
	DocsUrl           *string                         `json:"docs_url"`
	ContactUrl        *string                         `json:"contact_url"`
	TechStack         *[]string                       `json:"tech_stack"`
	Tags              *[]string                       `json:"tags"`
	RecruitingRoles   *[]string                       `json:"recruiting_roles"`
	PublicationStatus *model.ProjectPublicationStatus `json:"publication_status"`
	DevelopmentStatus *model.ProjectDevelopmentStatus `json:"development_status"`
	Members           *[]projectMutationMemberRequest `json:"members"`
	Images            *[]projectMutationImageRequest  `json:"images"`
}

type ownedProjectMemberResponse struct {
	Id         int                       `json:"id"`
	UserId     int                       `json:"user_id,omitempty"`
	Status     model.ProjectMemberStatus `json:"status"`
	Name       string                    `json:"name"`
	StudentId  string                    `json:"student_id,omitempty"`
	Role       string                    `json:"role"`
	AvatarUrl  string                    `json:"avatar_url,omitempty"`
	ProfileUrl string                    `json:"profile_url,omitempty"`
	SortOrder  int                       `json:"sort_order"`
}

type ownedProjectImageResponse struct {
	Id        int    `json:"id"`
	Url       string `json:"url"`
	SortOrder int    `json:"sort_order"`
}

type ownedProjectResponse struct {
	Id                int                            `json:"id"`
	OwnerId           int                            `json:"owner_id"`
	CategoryId        int                            `json:"category_id"`
	Title             string                         `json:"title"`
	Summary           string                         `json:"summary"`
	Description       string                         `json:"description"`
	ContributionGuide string                         `json:"contribution_guide,omitempty"`
	CoverImageUrl     string                         `json:"cover_image_url,omitempty"`
	RepositoryUrl     string                         `json:"repository_url,omitempty"`
	DemoUrl           string                         `json:"demo_url,omitempty"`
	DocsUrl           string                         `json:"docs_url,omitempty"`
	ContactUrl        string                         `json:"contact_url,omitempty"`
	TechStack         string                         `json:"tech_stack,omitempty"`
	Tags              string                         `json:"tags,omitempty"`
	RecruitingRoles   string                         `json:"recruiting_roles,omitempty"`
	PublicationStatus model.ProjectPublicationStatus `json:"publication_status"`
	DevelopmentStatus model.ProjectDevelopmentStatus `json:"development_status"`
	LikeCount         int64                          `json:"like_count"`
	ViewCount         int64                          `json:"view_count"`
	CreatedAt         int64                          `json:"created_at"`
	UpdatedAt         int64                          `json:"updated_at"`
	Category          *publicProjectCategory         `json:"category,omitempty"`
	Owner             *publicProjectOwner            `json:"owner,omitempty"`
	Members           []ownedProjectMemberResponse   `json:"members,omitempty"`
	Images            []ownedProjectImageResponse    `json:"images,omitempty"`
}

func ListMyProjects(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	projects, total, err := service.ListOwnedProjects(c.GetInt("id"), pageInfo.Page, pageInfo.PageSize)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	items := make([]ownedProjectResponse, 0, len(projects))
	for i := range projects {
		items = append(items, toOwnedProjectResponse(&projects[i]))
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(items)
	common.ApiSuccess(c, pageInfo)
}

func GetMyProject(c *gin.Context) {
	projectID, ok := parseProjectMutationID(c)
	if !ok {
		return
	}
	project, err := service.GetManagedProject(projectID, c.GetInt("id"), c.GetInt("role"))
	if err != nil {
		writeProjectMutationError(c, err)
		return
	}
	common.ApiSuccess(c, toOwnedProjectResponse(project))
}

func CreateProject(c *gin.Context) {
	var request projectMutationRequest
	if err := common.DecodeJson(c.Request.Body, &request); err != nil {
		common.ApiErrorT(c, ProjectInvalidRequestMessage)
		return
	}
	project, err := service.CreateProject(c.GetInt("id"), projectMutationInputFromRequest(request))
	if err != nil {
		writeProjectMutationError(c, err)
		return
	}
	common.ApiSuccess(c, toOwnedProjectResponse(project))
}

func UpdateProject(c *gin.Context) {
	projectID, ok := parseProjectMutationID(c)
	if !ok {
		return
	}
	var request projectMutationRequest
	if err := common.DecodeJson(c.Request.Body, &request); err != nil {
		common.ApiErrorT(c, ProjectInvalidRequestMessage)
		return
	}
	project, err := service.UpdateProject(
		projectID,
		c.GetInt("id"),
		c.GetInt("role"),
		projectUpdateInputFromRequest(request),
	)
	if err != nil {
		writeProjectMutationError(c, err)
		return
	}
	if c.GetInt("role") >= common.RoleAdminUser && c.GetInt("id") != project.OwnerId {
		recordManageAuditFor(c, project.OwnerId, "project.admin_update", map[string]any{
			"project_id": project.Id,
			"title":      project.Title,
		})
	}
	common.ApiSuccess(c, toOwnedProjectResponse(project))
}

func DeleteProject(c *gin.Context) {
	projectID, ok := parseProjectMutationID(c)
	if !ok {
		return
	}
	project, err := service.DeleteProject(projectID, c.GetInt("id"), c.GetInt("role"))
	if err != nil {
		writeProjectMutationError(c, err)
		return
	}
	if c.GetInt("role") >= common.RoleAdminUser && c.GetInt("id") != project.OwnerId {
		recordManageAuditFor(c, project.OwnerId, "project.admin_delete", map[string]any{
			"project_id": project.Id,
			"title":      project.Title,
		})
	}
	common.ApiSuccess(c, nil)
}

func parseProjectMutationID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, ProjectInvalidIDMessage)
		return 0, false
	}
	return id, true
}

func projectMutationInputFromRequest(request projectMutationRequest) service.ProjectMutationInput {
	input := service.ProjectMutationInput{}
	if request.CategoryId != nil {
		input.CategoryId = *request.CategoryId
	}
	if request.Title != nil {
		input.Title = *request.Title
	}
	if request.Summary != nil {
		input.Summary = *request.Summary
	}
	if request.Description != nil {
		input.Description = *request.Description
	}
	if request.ContributionGuide != nil {
		input.ContributionGuide = *request.ContributionGuide
	}
	if request.CoverImageUrl != nil {
		input.CoverImageUrl = *request.CoverImageUrl
	}
	if request.RepositoryUrl != nil {
		input.RepositoryUrl = *request.RepositoryUrl
	}
	if request.DemoUrl != nil {
		input.DemoUrl = *request.DemoUrl
	}
	if request.DocsUrl != nil {
		input.DocsUrl = *request.DocsUrl
	}
	if request.ContactUrl != nil {
		input.ContactUrl = *request.ContactUrl
	}
	if request.TechStack != nil {
		input.TechStack = *request.TechStack
	}
	if request.Tags != nil {
		input.Tags = *request.Tags
	}
	if request.RecruitingRoles != nil {
		input.RecruitingRoles = *request.RecruitingRoles
	}
	if request.PublicationStatus != nil {
		input.PublicationStatus = *request.PublicationStatus
	}
	if request.DevelopmentStatus != nil {
		input.DevelopmentStatus = *request.DevelopmentStatus
	}
	if request.Members != nil {
		input.Members = projectMemberInputsFromRequest(*request.Members)
	}
	if request.Images != nil {
		input.Images = projectImageInputsFromRequest(*request.Images)
	}
	return input
}

func projectUpdateInputFromRequest(request projectMutationRequest) service.ProjectUpdateInput {
	input := service.ProjectUpdateInput{
		CategoryId:        request.CategoryId,
		Title:             request.Title,
		Summary:           request.Summary,
		Description:       request.Description,
		ContributionGuide: request.ContributionGuide,
		CoverImageUrl:     request.CoverImageUrl,
		RepositoryUrl:     request.RepositoryUrl,
		DemoUrl:           request.DemoUrl,
		DocsUrl:           request.DocsUrl,
		ContactUrl:        request.ContactUrl,
		TechStack:         request.TechStack,
		Tags:              request.Tags,
		RecruitingRoles:   request.RecruitingRoles,
		PublicationStatus: request.PublicationStatus,
		DevelopmentStatus: request.DevelopmentStatus,
	}
	if request.Members != nil {
		members := projectMemberInputsFromRequest(*request.Members)
		input.Members = &members
	}
	if request.Images != nil {
		images := projectImageInputsFromRequest(*request.Images)
		input.Images = &images
	}
	return input
}

func projectMemberInputsFromRequest(values []projectMutationMemberRequest) []service.ProjectMemberInput {
	result := make([]service.ProjectMemberInput, 0, len(values))
	for _, member := range values {
		result = append(result, service.ProjectMemberInput{
			UserId:     member.UserId,
			Name:       member.Name,
			StudentId:  member.StudentId,
			Role:       member.Role,
			AvatarUrl:  member.AvatarUrl,
			ProfileUrl: member.ProfileUrl,
			SortOrder:  member.SortOrder,
		})
	}
	return result
}

func projectImageInputsFromRequest(values []projectMutationImageRequest) []service.ProjectImageInput {
	result := make([]service.ProjectImageInput, 0, len(values))
	for _, image := range values {
		result = append(result, service.ProjectImageInput{
			Url:       image.Url,
			SortOrder: image.SortOrder,
		})
	}
	return result
}

func toOwnedProjectResponse(project *model.Project) ownedProjectResponse {
	result := ownedProjectResponse{
		Id:                project.Id,
		OwnerId:           project.OwnerId,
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
		TechStack:         project.TechStack,
		Tags:              project.Tags,
		RecruitingRoles:   project.RecruitingRoles,
		PublicationStatus: project.PublicationStatus,
		DevelopmentStatus: project.DevelopmentStatus,
		LikeCount:         project.LikeCount,
		ViewCount:         project.ViewCount,
		CreatedAt:         project.CreatedAt,
		UpdatedAt:         project.UpdatedAt,
	}
	if project.Category.Id > 0 {
		category := toPublicProjectCategory(project.Category)
		result.Category = &category
	}
	if project.Owner.Id > 0 {
		result.Owner = &publicProjectOwner{
			Id:          project.Owner.Id,
			DisplayName: project.Owner.DisplayName,
		}
	}
	if len(project.Members) > 0 {
		result.Members = make([]ownedProjectMemberResponse, 0, len(project.Members))
		for _, member := range project.Members {
			result.Members = append(result.Members, ownedProjectMemberResponse{
				Id:         member.Id,
				UserId:     member.UserId,
				Status:     projectMemberResponseStatus(member.Status),
				Name:       member.Name,
				StudentId:  member.StudentId,
				Role:       member.Role,
				AvatarUrl:  member.AvatarUrl,
				ProfileUrl: member.ProfileUrl,
				SortOrder:  member.SortOrder,
			})
		}
	}
	if len(project.Images) > 0 {
		result.Images = make([]ownedProjectImageResponse, 0, len(project.Images))
		for _, image := range project.Images {
			result.Images = append(result.Images, ownedProjectImageResponse{
				Id:        image.Id,
				Url:       image.Url,
				SortOrder: image.SortOrder,
			})
		}
	}
	return result
}

func projectMemberResponseStatus(status model.ProjectMemberStatus) model.ProjectMemberStatus {
	if status == model.ProjectMemberStatusPending {
		return status
	}
	return model.ProjectMemberStatusAccepted
}

func writeProjectMutationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrProjectTitleRequired):
		common.ApiErrorT(c, ProjectTitleRequiredMessage)
	case errors.Is(err, service.ErrProjectTitleTooLong):
		common.ApiErrorT(c, ProjectTitleTooLongMessage)
	case errors.Is(err, service.ErrProjectSummaryRequired):
		common.ApiErrorT(c, ProjectSummaryRequiredMessage)
	case errors.Is(err, service.ErrProjectSummaryTooLong):
		common.ApiErrorT(c, ProjectSummaryTooLongMessage)
	case errors.Is(err, model.ErrProjectDescriptionTooLong):
		common.ApiErrorT(c, ProjectDescriptionTooLongMessage)
	case errors.Is(err, model.ErrProjectSearchTextTooLong):
		common.ApiErrorT(c, ProjectSearchTextTooLongMessage)
	case errors.Is(err, model.ErrProjectTechStackKeyTooLong):
		common.ApiErrorT(c, ProjectTechStackKeyTooLongMessage)
	case errors.Is(err, model.ErrProjectTagsKeyTooLong):
		common.ApiErrorT(c, ProjectTagsKeyTooLongMessage)
	case errors.Is(err, service.ErrProjectInvalidURL):
		common.ApiErrorT(c, ProjectInvalidURLMessage)
	case errors.Is(err, service.ErrProjectInvalidPublicationStatus):
		common.ApiErrorT(c, ProjectInvalidPublicationStatusMessage)
	case errors.Is(err, service.ErrProjectInvalidDevelopmentStatus):
		common.ApiErrorT(c, ProjectInvalidDevelopmentStatusMessage)
	case errors.Is(err, service.ErrProjectCategoryInvalidID):
		common.ApiErrorT(c, ProjectInvalidCategoryIDMessage)
	case errors.Is(err, service.ErrProjectCategoryNotFound):
		common.ApiErrorT(c, ProjectCategoryNotFoundMessage)
	case errors.Is(err, service.ErrProjectCategoryUnavailable):
		common.ApiErrorT(c, ProjectCategoryUnavailableMessage)
	case errors.Is(err, service.ErrProjectMemberNameRequired):
		common.ApiErrorT(c, ProjectMemberNameRequiredMessage)
	case errors.Is(err, service.ErrProjectMemberNameTooLong):
		common.ApiErrorT(c, ProjectMemberNameTooLongMessage)
	case errors.Is(err, service.ErrProjectMemberRoleRequired):
		common.ApiErrorT(c, ProjectMemberRoleRequiredMessage)
	case errors.Is(err, service.ErrProjectMemberRoleTooLong):
		common.ApiErrorT(c, ProjectMemberRoleTooLongMessage)
	case errors.Is(err, service.ErrProjectMemberStudentTooLong):
		common.ApiErrorT(c, ProjectMemberStudentTooLongMessage)
	case errors.Is(err, service.ErrProjectMemberUserNotFound):
		common.ApiErrorT(c, ProjectMemberUserNotFoundMessage)
	case errors.Is(err, service.ErrProjectMemberLinkedUserForbidden):
		common.ApiErrorT(c, ProjectMemberLinkedUserForbiddenMessage)
	case errors.Is(err, service.ErrProjectMemberStudentIdAmbiguous):
		common.ApiErrorT(c, ProjectMemberStudentIdAmbiguousMessage)
	case errors.Is(err, service.ErrProjectTooManyMembers):
		common.ApiErrorT(c, ProjectTooManyMembersMessage)
	case errors.Is(err, service.ErrProjectImageURLRequired):
		common.ApiErrorT(c, ProjectImageURLRequiredMessage)
	case errors.Is(err, service.ErrProjectImageUnavailable):
		common.ApiErrorT(c, ProjectImageUnavailableMessage)
	case errors.Is(err, service.ErrProjectTooManyImages):
		common.ApiErrorT(c, ProjectTooManyImagesMessage)
	case errors.Is(err, service.ErrProjectListEntryContainsComma):
		common.ApiErrorT(c, ProjectListEntryContainsCommaMessage)
	case errors.Is(err, service.ErrProjectForbidden):
		common.ApiErrorT(c, ProjectForbiddenMessage)
	case errors.Is(err, service.ErrProjectInvitationNotFound):
		common.ApiErrorT(c, ProjectInvitationNotFoundMessage)
	case errors.Is(err, service.ErrProjectInvitationNotPending):
		common.ApiErrorT(c, ProjectInvitationNotPendingMessage)
	case errors.Is(err, gorm.ErrRecordNotFound):
		common.ApiErrorT(c, ProjectNotFoundMessage)
	default:
		common.ApiError(c, err)
	}
}
