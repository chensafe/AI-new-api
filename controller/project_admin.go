package controller

import (
	"errors"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	ProjectCategoryNameExistsMessage     = "Project category name already exists"
	ProjectCategoryNameRequiredMessage   = "Project category name is required"
	ProjectCategoryNameTooLongMessage    = "Project category name is too long"
	ProjectCategoryInUseMessage          = "Project category is still in use"
	ProjectCategoryNotFoundMessage       = "Project category not found"
	ProjectCategoryInvalidIDMessage      = "Invalid project category ID"
	ProjectCategoryInvalidRequestMessage = "Invalid project category request"
)

type projectCategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
	Enabled     *bool  `json:"enabled"`
}

type adminProjectResponse struct {
	Id                int                            `json:"id"`
	Title             string                         `json:"title"`
	Summary           string                         `json:"summary"`
	PublicationStatus model.ProjectPublicationStatus `json:"publication_status"`
	DevelopmentStatus model.ProjectDevelopmentStatus `json:"development_status"`
	LikeCount         int64                          `json:"like_count"`
	ViewCount         int64                          `json:"view_count"`
	UpdatedAt         int64                          `json:"updated_at"`
	Owner             *publicProjectOwner            `json:"owner,omitempty"`
	Category          *publicProjectCategory         `json:"category,omitempty"`
}

func ListAdminProjects(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	categoryID := 0
	if rawCategoryID, exists := c.GetQuery("category_id"); exists {
		parsed, err := strconv.Atoi(strings.TrimSpace(rawCategoryID))
		if err != nil || parsed <= 0 {
			common.ApiErrorT(c, ProjectInvalidCategoryIDMessage)
			return
		}
		categoryID = parsed
	}
	projects, total, err := model.ListAdminProjects(model.ProjectAdminListOptions{
		Search:            c.Query("search"),
		CategoryId:        categoryID,
		PublicationStatus: model.ProjectPublicationStatus(c.Query("publication_status")),
		DevelopmentStatus: model.ProjectDevelopmentStatus(c.Query("development_status")),
		Page:              pageInfo.Page,
		PageSize:          pageInfo.PageSize,
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	items := make([]adminProjectResponse, 0, len(projects))
	for i := range projects {
		project := &projects[i]
		item := adminProjectResponse{
			Id: project.Id, Title: project.Title, Summary: project.Summary,
			PublicationStatus: project.PublicationStatus,
			DevelopmentStatus: project.DevelopmentStatus,
			LikeCount:         project.LikeCount, ViewCount: project.ViewCount,
			UpdatedAt: project.UpdatedAt,
		}
		if project.Owner.Id > 0 {
			item.Owner = &publicProjectOwner{Id: project.Owner.Id, DisplayName: project.Owner.DisplayName}
		}
		if project.Category.Id > 0 {
			category := toPublicProjectCategory(project.Category)
			item.Category = &category
		}
		items = append(items, item)
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(items)
	common.ApiSuccess(c, pageInfo)
}

func GetProjectAdminOverview(c *gin.Context) {
	overview, err := model.GetProjectAdminOverview()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, overview)
}

func GetProjectCategories(c *gin.Context) {
	categories, err := model.ListProjectCategories()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, categories)
}

func CreateProjectCategory(c *gin.Context) {
	var req projectCategoryRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiErrorT(c, ProjectCategoryInvalidRequestMessage)
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	category := &model.ProjectCategory{
		Name:        req.Name,
		Description: strings.TrimSpace(req.Description),
		SortOrder:   req.SortOrder,
		Enabled:     enabled,
	}
	if err := model.CreateProjectCategory(category); err != nil {
		writeProjectCategoryError(c, err)
		return
	}
	common.ApiSuccess(c, category)
}

func UpdateProjectCategory(c *gin.Context) {
	id, ok := parseProjectCategoryID(c)
	if !ok {
		return
	}
	var req projectCategoryRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiErrorT(c, ProjectCategoryInvalidRequestMessage)
		return
	}
	category, err := model.GetProjectCategoryById(id)
	if err != nil {
		writeProjectCategoryError(c, err)
		return
	}
	category.Name = req.Name
	category.Description = strings.TrimSpace(req.Description)
	category.SortOrder = req.SortOrder
	if req.Enabled != nil {
		category.Enabled = *req.Enabled
	}
	if err := model.UpdateProjectCategory(category); err != nil {
		writeProjectCategoryError(c, err)
		return
	}
	common.ApiSuccess(c, category)
}

func DeleteProjectCategory(c *gin.Context) {
	id, ok := parseProjectCategoryID(c)
	if !ok {
		return
	}
	if err := model.DeleteProjectCategory(id); err != nil {
		writeProjectCategoryError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

func parseProjectCategoryID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, ProjectCategoryInvalidIDMessage)
		return 0, false
	}
	return id, true
}

func writeProjectCategoryError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrProjectCategoryNameExists):
		common.ApiErrorT(c, ProjectCategoryNameExistsMessage)
	case errors.Is(err, model.ErrProjectCategoryNameRequired):
		common.ApiErrorT(c, ProjectCategoryNameRequiredMessage)
	case errors.Is(err, model.ErrProjectCategoryNameTooLong):
		common.ApiErrorT(c, ProjectCategoryNameTooLongMessage)
	case errors.Is(err, model.ErrProjectCategoryInUse):
		common.ApiErrorT(c, ProjectCategoryInUseMessage)
	case errors.Is(err, gorm.ErrRecordNotFound):
		common.ApiErrorT(c, ProjectCategoryNotFoundMessage)
	default:
		common.ApiError(c, err)
	}
}
