package controller

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func callPublicProjectHandler(t *testing.T, handler gin.HandlerFunc, projectID, userID int) map[string]any {
	t.Helper()
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	path := "/api/projects"
	if projectID > 0 {
		path += "/" + strconv.Itoa(projectID)
		context.Params = gin.Params{{Key: "id", Value: strconv.Itoa(projectID)}}
	}
	context.Request = httptest.NewRequest(http.MethodGet, path, nil)
	if userID > 0 {
		context.Set("id", userID)
	}
	handler(context)

	var response struct {
		Success bool           `json:"success"`
		Data    map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	return response.Data
}

func TestProjectVisibilityContactRequiresAuthenticatedUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	require.NoError(t, db.AutoMigrate(&model.ProjectMember{}, &model.ProjectImage{}))

	owner := model.User{
		Username:    "2401170103",
		Password:    "unused",
		DisplayName: "Project Owner",
		StudentId:   "2401170103",
		Email:       "owner@example.com",
		AffCode:     "public-project-owner",
	}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Developer Tools", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Public Project",
		Summary:           "Public summary",
		Description:       "Public description",
		ContactUrl:        "https://example.com/contact",
		TechStack:         "Go",
		Tags:              "tools",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&project).Error)
	require.NoError(t, db.Create(&model.ProjectMember{
		ProjectId: project.Id,
		UserId:    owner.Id,
		Name:      owner.DisplayName,
		StudentId: owner.StudentId,
		Role:      "Maintainer",
	}).Error)

	anonymous := callPublicProjectHandler(t, GetPublishedProject, project.Id, 0)
	assert.NotContains(t, anonymous, "contact_url")
	assertOwnerAndMemberFieldsAreSafe(t, anonymous)

	authenticated := callPublicProjectHandler(t, GetPublishedProject, project.Id, owner.Id)
	assert.Equal(t, "https://example.com/contact", authenticated["contact_url"])
	assertOwnerAndMemberFieldsAreSafe(t, authenticated)
}

func assertOwnerAndMemberFieldsAreSafe(t *testing.T, project map[string]any) {
	t.Helper()
	owner, ok := project["owner"].(map[string]any)
	require.True(t, ok)
	for _, forbidden := range []string{"password", "student_id", "email", "username", "access_token"} {
		assert.NotContains(t, owner, forbidden)
	}
	members, ok := project["members"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, members)
	member, ok := members[0].(map[string]any)
	require.True(t, ok)
	for _, forbidden := range []string{"student_id", "user_id"} {
		assert.NotContains(t, member, forbidden)
	}
	category, ok := project["category"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, category, "name_key")
}

func TestProjectPublicCategoriesOnlyReturnsEnabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	require.NoError(t, db.Create(&[]model.ProjectCategory{
		{Name: "First", SortOrder: 2, Enabled: true},
		{Name: "Hidden", SortOrder: 1, Enabled: false},
		{Name: "Second", SortOrder: 1, Enabled: true},
	}).Error)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/project-categories", nil)
	ListEnabledProjectCategories(context)

	var response struct {
		Success bool                    `json:"success"`
		Data    []model.ProjectCategory `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	require.Len(t, response.Data, 2)
	assert.Equal(t, []string{"Second", "First"}, []string{response.Data[0].Name, response.Data[1].Name})
}
