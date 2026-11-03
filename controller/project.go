package controller

import (
	"errors"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	ProjectNotFoundMessage  = "Project not found"
	ProjectInvalidIDMessage = "Invalid project ID"
)

type publicProjectOwner struct {
	Id          int    `json:"id"`
	DisplayName string `json:"display_name"`
}

type publicProjectCategory struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	SortOrder   int    `json:"sort_order"`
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

type publicProject struct {
	Id                int                            `json:"id"`
	Title             string                         `json:"title"`
	Summary           string                         `json:"summary"`
	Description       string                         `json:"description"`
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
	Owner             *publicProjectOwner            `json:"owner,omitempty"`
	Category          *publicProjectCategory         `json:"category,omitempty"`
	Members           []publicProjectMember          `json:"members,omitempty"`
	Images            []publicProjectImage           `json:"images,omitempty"`
}

func ListPublishedProjects(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	categoryID, _ := strconv.Atoi(c.Query("category_id"))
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

	items := make([]publicProject, 0, len(projects))
	for i := range projects {
		items = append(items, toPublicProject(&projects[i], false))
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
	project, err := model.GetPublishedProject(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			common.ApiErrorT(c, ProjectNotFoundMessage)
			return
		}
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, toPublicProject(project, c.GetInt("id") > 0))
}

func ListEnabledProjectCategories(c *gin.Context) {
	categories, err := model.ListEnabledProjectCategories()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, categories)
}

func toPublicProject(project *model.Project, includeContact bool) publicProject {
	result := publicProject{
		Id:                project.Id,
		Title:             project.Title,
		Summary:           project.Summary,
		Description:       project.Description,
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
		result.Category = &publicProjectCategory{
			Id:          project.Category.Id,
			Name:        project.Category.Name,
			Description: project.Category.Description,
			SortOrder:   project.Category.SortOrder,
		}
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
