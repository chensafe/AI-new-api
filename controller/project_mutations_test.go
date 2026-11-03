package controller

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type projectMutationTestResponse struct {
	Success    bool                 `json:"success"`
	Message    string               `json:"message"`
	MessageKey string               `json:"message_key"`
	Data       ownedProjectResponse `json:"data"`
}

func useProjectMutationTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := useProjectCategoryTestDB(t, "sqlite", "")
	require.NoError(t, db.AutoMigrate(&model.ProjectMember{}, &model.ProjectImage{}))
	return db
}

func callProjectMutationHandler(t *testing.T, handler gin.HandlerFunc, method, path string, body any, projectID, userID, role int) *httptest.ResponseRecorder {
	t.Helper()
	var encoded []byte
	var err error
	if body != nil {
		encoded, err = common.Marshal(body)
		require.NoError(t, err)
	}
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(method, path, bytes.NewReader(encoded))
	context.Set("id", userID)
	context.Set("role", role)
	if projectID > 0 {
		context.Params = gin.Params{{Key: "id", Value: strconv.Itoa(projectID)}}
	}
	handler(context)
	return recorder
}

func validProjectMutationRequestBody(categoryID int) map[string]any {
	return map[string]any{
		"category_id":        categoryID,
		"title":              "Project Toolkit",
		"summary":            "A useful project toolkit",
		"description":        "## Overview\n\nProject details.",
		"cover_image_url":    "/api/project-images/cover.png",
		"repository_url":     "https://example.com/repository",
		"demo_url":           "https://example.com/demo",
		"docs_url":           "https://example.com/docs",
		"contact_url":        "https://example.com/contact",
		"tech_stack":         []string{"Go", "React"},
		"tags":               []string{"developer-tools", "ai"},
		"recruiting_roles":   []string{"Backend maintainer"},
		"publication_status": model.ProjectPublicationStatusPublished,
		"development_status": model.ProjectDevelopmentStatusRecruiting,
		"members": []map[string]any{{
			"name":        "External Member",
			"student_id":  "external-1",
			"role":        "Maintainer",
			"avatar_url":  "/api/project-images/avatar.png",
			"profile_url": "https://example.com/profile",
			"sort_order":  1,
		}},
		"images": []map[string]any{{
			"url":        "/api/project-images/screenshot.png",
			"sort_order": 1,
		}},
	}
}

func decodeProjectMutationTestResponse(t *testing.T, recorder *httptest.ResponseRecorder) projectMutationTestResponse {
	t.Helper()
	var response projectMutationTestResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	return response
}

func TestProjectCRUDControllerCreateAndUpdate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "controller-owner", Password: "unused", DisplayName: "Controller Owner", AffCode: "controller-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Controller Tools", Enabled: true}
	require.NoError(t, db.Create(&category).Error)

	create := callProjectMutationHandler(
		t,
		CreateProject,
		http.MethodPost,
		"/api/projects",
		validProjectMutationRequestBody(category.Id),
		0,
		owner.Id,
		common.RoleCommonUser,
	)
	created := decodeProjectMutationTestResponse(t, create)
	require.True(t, created.Success, create.Body.String())
	require.NotZero(t, created.Data.Id)
	assert.Equal(t, "Project Toolkit", created.Data.Title)
	assert.Equal(t, "Go, React", created.Data.TechStack)
	require.Len(t, created.Data.Members, 1)
	require.Len(t, created.Data.Images, 1)

	updateBody := validProjectMutationRequestBody(category.Id)
	updateBody["title"] = "Controller Updated"
	updateBody["tech_stack"] = []string{"Rust", "React"}
	updateBody["publication_status"] = model.ProjectPublicationStatusUnlisted
	updateBody["members"] = []map[string]any{{"name": "Replacement Member", "role": "Maintainer"}}
	updateBody["images"] = []map[string]any{{"url": "/api/project-images/replacement.png"}}
	update := callProjectMutationHandler(
		t,
		UpdateProject,
		http.MethodPatch,
		"/api/projects/"+strconv.Itoa(created.Data.Id),
		updateBody,
		created.Data.Id,
		owner.Id,
		common.RoleCommonUser,
	)
	updated := decodeProjectMutationTestResponse(t, update)
	require.True(t, updated.Success, update.Body.String())
	assert.Equal(t, "Controller Updated", updated.Data.Title)
	assert.Equal(t, "Rust, React", updated.Data.TechStack)
	assert.Equal(t, model.ProjectPublicationStatusUnlisted, updated.Data.PublicationStatus)
	require.Len(t, updated.Data.Members, 1)
	assert.Equal(t, "Replacement Member", updated.Data.Members[0].Name)
	require.Len(t, updated.Data.Images, 1)
	assert.Equal(t, "/api/project-images/replacement.png", updated.Data.Images[0].Url)
}

func TestProjectMutationControllerRejectsInvalidURLs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "invalid-url-owner", Password: "unused", AffCode: "invalid-url-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Invalid URL", Enabled: true}
	require.NoError(t, db.Create(&category).Error)

	for _, field := range []string{"repository_url", "demo_url", "docs_url", "contact_url"} {
		t.Run(field, func(t *testing.T) {
			body := validProjectMutationRequestBody(category.Id)
			body[field] = "javascript:alert(1)"
			recorder := callProjectMutationHandler(
				t,
				CreateProject,
				http.MethodPost,
				"/api/projects",
				body,
				0,
				owner.Id,
				common.RoleCommonUser,
			)
			response := decodeProjectMutationTestResponse(t, recorder)
			assert.False(t, response.Success)
			assert.Equal(t, ProjectInvalidURLMessage, response.MessageKey)
		})
	}
}

func TestProjectMutationControllerCategoryUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "unavailable-category-owner", Password: "unused", AffCode: "unavailable-category-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Unavailable", Enabled: false}
	require.NoError(t, db.Create(&category).Error)

	recorder := callProjectMutationHandler(
		t,
		CreateProject,
		http.MethodPost,
		"/api/projects",
		validProjectMutationRequestBody(category.Id),
		0,
		owner.Id,
		common.RoleCommonUser,
	)
	response := decodeProjectMutationTestResponse(t, recorder)
	assert.False(t, response.Success)
	assert.Equal(t, ProjectCategoryUnavailableMessage, response.MessageKey)
}

func TestProjectMutationControllerRejectsNonPositiveCategoryID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "invalid-category-id-owner", Password: "unused", AffCode: "invalid-category-id-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Original Category", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Original Project",
		Summary:           "Original summary",
		Description:       "Original description",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&project).Error)

	for _, categoryID := range []int{0, -1} {
		t.Run(strconv.Itoa(categoryID), func(t *testing.T) {
			recorder := callProjectMutationHandler(
				t,
				UpdateProject,
				http.MethodPatch,
				"/api/projects/"+strconv.Itoa(project.Id),
				map[string]any{"category_id": categoryID},
				project.Id,
				owner.Id,
				common.RoleCommonUser,
			)
			response := decodeProjectMutationTestResponse(t, recorder)
			assert.False(t, response.Success)
			assert.Equal(t, ProjectInvalidCategoryIDMessage, response.MessageKey)

			var stored model.Project
			require.NoError(t, db.First(&stored, project.Id).Error)
			assert.Equal(t, category.Id, stored.CategoryId)
		})
	}
}

func TestProjectMutationControllerOwnershipAndAdminOverride(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "ownership-owner", Password: "unused", AffCode: "ownership-owner-aff"}
	other := model.User{Username: "ownership-other", Password: "unused", AffCode: "ownership-other-aff"}
	admin := model.User{
		Username: "ownership-admin",
		Password: "unused",
		AffCode:  "ownership-admin-aff",
		Role:     common.RoleAdminUser,
	}
	require.NoError(t, db.Create(&owner).Error)
	require.NoError(t, db.Create(&other).Error)
	require.NoError(t, db.Create(&admin).Error)
	category := model.ProjectCategory{Name: "Ownership", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Owned Project",
		Summary:           "Owned summary",
		Description:       "Owned description",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&project).Error)

	updateBody := validProjectMutationRequestBody(category.Id)
	forbiddenUpdate := callProjectMutationHandler(
		t,
		UpdateProject,
		http.MethodPatch,
		"/api/projects/"+strconv.Itoa(project.Id),
		updateBody,
		project.Id,
		other.Id,
		common.RoleCommonUser,
	)
	response := decodeProjectMutationTestResponse(t, forbiddenUpdate)
	assert.False(t, response.Success)
	assert.Equal(t, ProjectForbiddenMessage, response.MessageKey)

	forbiddenDelete := callProjectMutationHandler(
		t,
		DeleteProject,
		http.MethodDelete,
		"/api/projects/"+strconv.Itoa(project.Id),
		nil,
		project.Id,
		other.Id,
		common.RoleCommonUser,
	)
	response = decodeProjectMutationTestResponse(t, forbiddenDelete)
	assert.False(t, response.Success)
	assert.Equal(t, ProjectForbiddenMessage, response.MessageKey)

	updateBody["title"] = "Admin Updated"
	adminUpdate := callProjectMutationHandler(
		t,
		UpdateProject,
		http.MethodPatch,
		"/api/projects/"+strconv.Itoa(project.Id),
		updateBody,
		project.Id,
		admin.Id,
		common.RoleAdminUser,
	)
	response = decodeProjectMutationTestResponse(t, adminUpdate)
	require.True(t, response.Success, adminUpdate.Body.String())
	assert.Equal(t, "Admin Updated", response.Data.Title)
	assert.Equal(t, owner.Id, response.Data.OwnerId)

	adminDelete := callProjectMutationHandler(
		t,
		DeleteProject,
		http.MethodDelete,
		"/api/projects/"+strconv.Itoa(project.Id),
		nil,
		project.Id,
		admin.Id,
		common.RoleAdminUser,
	)
	require.Contains(t, adminDelete.Body.String(), `"success":true`, adminDelete.Body.String())
	assert.ErrorIs(t, db.First(&model.Project{}, project.Id).Error, gorm.ErrRecordNotFound)
}

func TestProjectMutationControllerStatusOnlyUpdatePreservesFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "status-only-owner", Password: "unused", AffCode: "status-only-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Status Only", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Status Only Project",
		Summary:           "Status only summary",
		Description:       "Status only description",
		RepositoryUrl:     "https://example.com/repository",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&project).Error)
	require.NoError(t, db.Create(&model.ProjectMember{
		ProjectId: project.Id,
		Name:      "Existing Member",
		Role:      "Maintainer",
	}).Error)
	require.NoError(t, db.Create(&model.ProjectImage{
		ProjectId: project.Id,
		Url:       "/api/project-images/existing.png",
	}).Error)

	recorder := callProjectMutationHandler(
		t,
		UpdateProject,
		http.MethodPatch,
		"/api/projects/"+strconv.Itoa(project.Id),
		map[string]any{"publication_status": model.ProjectPublicationStatusUnlisted},
		project.Id,
		owner.Id,
		common.RoleCommonUser,
	)
	response := decodeProjectMutationTestResponse(t, recorder)
	require.True(t, response.Success, recorder.Body.String())
	assert.Equal(t, model.ProjectPublicationStatusUnlisted, response.Data.PublicationStatus)
	assert.Equal(t, project.Title, response.Data.Title)
	assert.Equal(t, project.Summary, response.Data.Summary)
	assert.Equal(t, project.Description, response.Data.Description)
	assert.Equal(t, project.RepositoryUrl, response.Data.RepositoryUrl)
	require.Len(t, response.Data.Members, 1)
	require.Len(t, response.Data.Images, 1)
}

func TestProjectMutationControllerMapsBudgetErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "budget-controller-owner", Password: "unused", AffCode: "budget-controller-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Budget Controller", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	body := validProjectMutationRequestBody(category.Id)
	body["description"] = strings.Repeat("a", model.ProjectDescriptionMaxBytes+1)

	recorder := callProjectMutationHandler(
		t,
		CreateProject,
		http.MethodPost,
		"/api/projects",
		body,
		0,
		owner.Id,
		common.RoleCommonUser,
	)
	response := decodeProjectMutationTestResponse(t, recorder)
	assert.False(t, response.Success)
	assert.Equal(t, ProjectDescriptionTooLongMessage, response.MessageKey)
}
