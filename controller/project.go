package controller

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	ProjectNotFoundMessage          = "Project not found"
	ProjectInvalidIDMessage         = "Invalid project ID"
	ProjectInvalidCategoryIDMessage = "Invalid project category ID"
)

type publicProjectOwner struct {
	Id          int    `json:"id"`
	DisplayName string `json:"display_name"`
}

type publicProjectCategory struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

type publicProjectListMember struct {
	Id        int    `json:"id"`
	Name      string `json:"name"`
	AvatarUrl string `json:"avatar_url,omitempty"`
	SortOrder int    `json:"sort_order"`
}

type publicProjectMember struct {
	Id         int    `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	AvatarUrl  string `json:"avatar_url,omitempty"`
	ProfileUrl string `json:"profile_url,omitempty"`
	SortOrder  int    `json:"sort_order"`
}

type publicProjectImage struct {
	Id        int    `json:"id"`
	Url       string `json:"url"`
	SortOrder int    `json:"sort_order"`
}

type projectInvitationResponse struct {
	Id             int    `json:"id"`
	ProjectId      int    `json:"project_id"`
	ProjectTitle   string `json:"project_title"`
	ProjectSummary string `json:"project_summary"`
	OwnerId        int    `json:"owner_id"`
	OwnerName      string `json:"owner_name"`
	Role           string `json:"role"`
	CreatedAt      int64  `json:"created_at"`
}

type publicProjectList struct {
	Id                int                            `json:"id"`
	Title             string                         `json:"title"`
	Summary           string                         `json:"summary"`
	CoverImageUrl     string                         `json:"cover_image_url,omitempty"`
	TechStack         string                         `json:"tech_stack,omitempty"`
	Tags              string                         `json:"tags,omitempty"`
	PublicationStatus model.ProjectPublicationStatus `json:"publication_status"`
	DevelopmentStatus model.ProjectDevelopmentStatus `json:"development_status"`
	LikeCount         int64                          `json:"like_count"`
	ViewCount         int64                          `json:"view_count"`
	CreatedAt         int64                          `json:"created_at"`
	UpdatedAt         int64                          `json:"updated_at"`
	Category          *publicProjectCategory         `json:"category,omitempty"`
	Members           []publicProjectListMember      `json:"members,omitempty"`
}

type publicProjectDetail struct {
	Id                int                            `json:"id"`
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
	LikedByMe         *bool                          `json:"liked_by_me,omitempty"`
	CreatedAt         int64                          `json:"created_at"`
	UpdatedAt         int64                          `json:"updated_at"`
	Owner             *publicProjectOwner            `json:"owner,omitempty"`
	Category          *publicProjectCategory         `json:"category,omitempty"`
	Members           []publicProjectMember          `json:"members,omitempty"`
	Images            []publicProjectImage           `json:"images,omitempty"`
}

func ListPublishedProjects(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	categoryID := 0
	if rawCategoryID, exists := c.GetQuery("category_id"); exists {
		parsed, err := strconv.Atoi(strings.TrimSpace(rawCategoryID))
		if err != nil || parsed <= 0 {
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectInvalidCategoryIDMessage))
			return
		}
		categoryID = parsed
	}
	projects, total, err := model.ListPublishedProjects(model.ProjectListOptions{
		Search:            c.Query("search"),
		CategoryId:        categoryID,
		Technology:        c.Query("technology"),
		Tag:               c.Query("tag"),
		DevelopmentStatus: model.ProjectDevelopmentStatus(c.Query("development_status")),
		Sort:              c.Query("sort"),
		Page:              pageInfo.Page,
		PageSize:          pageInfo.PageSize,
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}

	items := make([]publicProjectList, 0, len(projects))
	for i := range projects {
		items = append(items, toPublicProjectList(&projects[i]))
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(items)
	common.ApiSuccess(c, pageInfo)
}

func GetPublishedProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, ProjectInvalidIDMessage)
		return
	}
	project, err := model.GetProjectById(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			common.ApiErrorT(c, ProjectNotFoundMessage)
			return
		}
		common.ApiError(c, err)
		return
	}
	userID := c.GetInt("id")
	if project.PublicationStatus != model.ProjectPublicationStatusPublished &&
		userID != project.OwnerId && c.GetInt("role") < common.RoleAdminUser {
		common.ApiErrorT(c, ProjectNotFoundMessage)
		return
	}
	var likedByMe *bool
	if userID > 0 {
		liked, err := projectLikedByUser(project.Id, userID)
		if err != nil {
			common.SysError(common.LogText(
				"failed to read project like state project_id=%d error=%q",
				project.Id,
				err.Error(),
			))
		} else {
			likedByMe = &liked
		}
	}
	if project.PublicationStatus == model.ProjectPublicationStatusPublished {
		view, err := recordProjectView(project.Id, projectViewerKey(c))
		if err != nil {
			common.SysError(common.LogText(
				"failed to record project view project_id=%d error=%q",
				project.Id,
				err.Error(),
			))
		} else {
			project.ViewCount = view.ViewCount
		}
	}
	common.ApiSuccess(c, toPublicProjectDetail(project, userID > 0, likedByMe))
}

func ListProjectInvitations(c *gin.Context) {
	invitations, err := service.ListProjectInvitations(c.GetInt("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	result := make([]projectInvitationResponse, 0, len(invitations))
	for _, invitation := range invitations {
		result = append(result, projectInvitationResponse{
			Id:             invitation.Id,
			ProjectId:      invitation.ProjectId,
			ProjectTitle:   invitation.ProjectTitle,
			ProjectSummary: invitation.ProjectSummary,
			OwnerId:        invitation.OwnerId,
			OwnerName:      invitation.OwnerName,
			Role:           invitation.Role,
			CreatedAt:      invitation.CreatedAt,
		})
	}
	common.ApiSuccess(c, result)
}

func AcceptProjectInvitation(c *gin.Context) {
	invitationID, ok := parseProjectInvitationID(c)
	if !ok {
		return
	}
	if err := service.AcceptProjectInvitation(invitationID, c.GetInt("id")); err != nil {
		writeProjectMutationError(c, err)
		return
	}
	common.ApiSuccessT(c, "Project invitation accepted", nil)
}

func DeclineProjectInvitation(c *gin.Context) {
	invitationID, ok := parseProjectInvitationID(c)
	if !ok {
		return
	}
	if err := service.DeclineProjectInvitation(invitationID, c.GetInt("id")); err != nil {
		writeProjectMutationError(c, err)
		return
	}
	common.ApiSuccessT(c, "Project invitation declined", nil)
}

func parseProjectInvitationID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("invitationId"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, ProjectInvitationNotFoundMessage)
		return 0, false
	}
	return id, true
}

func ListEnabledProjectCategories(c *gin.Context) {
	categories, err := model.ListEnabledProjectCategories()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	result := make([]publicProjectCategory, 0, len(categories))
	for _, category := range categories {
		result = append(result, toPublicProjectCategory(category))
	}
	common.ApiSuccess(c, result)
}

func toPublicProjectList(project *model.Project) publicProjectList {
	result := publicProjectList{
		Id:                project.Id,
		Title:             project.Title,
		Summary:           project.Summary,
		CoverImageUrl:     project.CoverImageUrl,
		TechStack:         project.TechStack,
		Tags:              project.Tags,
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
	if memberCount := min(len(project.Members), 3); memberCount > 0 {
		result.Members = make([]publicProjectListMember, 0, memberCount)
		for _, member := range project.Members[:memberCount] {
			result.Members = append(result.Members, publicProjectListMember{
				Id:        member.Id,
				Name:      member.Name,
				AvatarUrl: member.AvatarUrl,
				SortOrder: member.SortOrder,
			})
		}
	}
	return result
}

func toPublicProjectDetail(project *model.Project, includeContact bool, likedByMe *bool) publicProjectDetail {
	result := publicProjectDetail{
		Id:                project.Id,
		Title:             project.Title,
		Summary:           project.Summary,
		Description:       project.Description,
		ContributionGuide: project.ContributionGuide,
		CoverImageUrl:     project.CoverImageUrl,
		RepositoryUrl:     project.RepositoryUrl,
		DemoUrl:           project.DemoUrl,
		DocsUrl:           project.DocsUrl,
		TechStack:         project.TechStack,
		Tags:              project.Tags,
		RecruitingRoles:   project.RecruitingRoles,
		PublicationStatus: project.PublicationStatus,
		DevelopmentStatus: project.DevelopmentStatus,
		LikeCount:         project.LikeCount,
		ViewCount:         project.ViewCount,
		LikedByMe:         likedByMe,
		CreatedAt:         project.CreatedAt,
		UpdatedAt:         project.UpdatedAt,
	}
	if includeContact {
		result.ContactUrl = project.ContactUrl
	}
	if project.Owner.Id > 0 {
		result.Owner = &publicProjectOwner{
			Id:          project.Owner.Id,
			DisplayName: project.Owner.DisplayName,
		}
	}
	if project.Category.Id > 0 {
		category := toPublicProjectCategory(project.Category)
		result.Category = &category
	}
	if len(project.Members) > 0 {
		result.Members = make([]publicProjectMember, 0, len(project.Members))
		for _, member := range project.Members {
			result.Members = append(result.Members, publicProjectMember{
				Id:         member.Id,
				Name:       member.Name,
				Role:       member.Role,
				AvatarUrl:  member.AvatarUrl,
				ProfileUrl: member.ProfileUrl,
				SortOrder:  member.SortOrder,
			})
		}
	}
	if len(project.Images) > 0 {
		result.Images = make([]publicProjectImage, 0, len(project.Images))
		for _, image := range project.Images {
			result.Images = append(result.Images, publicProjectImage{
				Id:        image.Id,
				Url:       image.Url,
				SortOrder: image.SortOrder,
			})
		}
	}
	return result
}

func toPublicProjectCategory(category model.ProjectCategory) publicProjectCategory {
	return publicProjectCategory{
		Id:          category.Id,
		Name:        category.Name,
		Description: category.Description,
		SortOrder:   category.SortOrder,
	}
}
