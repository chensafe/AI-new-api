package controller

import (
	"net/http"
	"net/http/httptest"
	"slices"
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
	recorder := performPublicProjectHandler(handler, "/api/projects", projectID, userID)

	var response struct {
		Success bool           `json:"success"`
		Data    map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	return response.Data
}

func performPublicProjectHandler(handler gin.HandlerFunc, path string, projectID, userID int) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	if projectID > 0 {
		context.Params = gin.Params{{Key: "id", Value: strconv.Itoa(projectID)}}
	}
	context.Request = httptest.NewRequest(http.MethodGet, path, nil)
	if userID > 0 {
		context.Set("id", userID)
	}
	handler(context)
	return recorder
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
	assert.Equal(t, "Public description", authenticated["description"])
	assertOwnerAndMemberFieldsAreSafe(t, authenticated)
}

func TestProjectPublicListUsesCardDTO(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	require.NoError(t, db.AutoMigrate(&model.ProjectMember{}, &model.ProjectImage{}))

	owner := model.User{
		Username:    "2401170103",
		Password:    "unused",
		DisplayName: "Project Owner",
		StudentId:   "2401170103",
		Email:       "owner@example.com",
		AffCode:     "card-project-owner",
	}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Developer Tools", Description: "Tools", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Card Project",
		Summary:           "Card summary",
		Description:       "Detail-only markdown",
		CoverImageUrl:     "https://example.com/cover.png",
		RepositoryUrl:     "https://example.com/repo",
		DemoUrl:           "https://example.com/demo",
		DocsUrl:           "https://example.com/docs",
		ContactUrl:        "https://example.com/contact",
		TechStack:         "Go, React",
		Tags:              "tools, ai",
		RecruitingRoles:   "Backend maintainer",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusRecruiting,
		LikeCount:         12,
		ViewCount:         34,
	}
	require.NoError(t, db.Create(&project).Error)
	for i := 1; i <= 4; i++ {
		require.NoError(t, db.Create(&model.ProjectMember{
			ProjectId:  project.Id,
			UserId:     owner.Id,
			Name:       "Member " + strconv.Itoa(i),
			StudentId:  "student-" + strconv.Itoa(i),
			Role:       "Role " + strconv.Itoa(i),
			AvatarUrl:  "https://example.com/avatar-" + strconv.Itoa(i) + ".png",
			ProfileUrl: "https://example.com/profile-" + strconv.Itoa(i),
			SortOrder:  i,
		}).Error)
	}
	require.NoError(t, db.Create(&model.ProjectImage{
		ProjectId: project.Id,
		Url:       "https://example.com/screenshot.png",
		SortOrder: 1,
	}).Error)

	recorder := performPublicProjectHandler(ListPublishedProjects, "/api/projects", 0, owner.Id)
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			Items []map[string]any `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	require.Len(t, response.Data.Items, 1)
	item := response.Data.Items[0]
	for _, field := range []string{"description", "repository_url", "demo_url", "docs_url", "contact_url", "recruiting_roles", "owner", "images"} {
		assert.NotContains(t, item, field)
	}
	for _, field := range []string{"id", "title", "summary", "cover_image_url", "tech_stack", "tags", "publication_status", "development_status", "like_count", "view_count", "created_at", "updated_at", "category", "members"} {
		assert.Contains(t, item, field)
	}

	categoryDTO, ok := item["category"].(map[string]any)
	require.True(t, ok)
	assert.Len(t, categoryDTO, 4)
	assert.Equal(t, []string{"description", "id", "name", "sort_order"}, sortedMapKeys(categoryDTO))

	members, ok := item["members"].([]any)
	require.True(t, ok)
	require.Len(t, members, 3)
	for _, rawMember := range members {
		member, ok := rawMember.(map[string]any)
		require.True(t, ok)
		assert.Equal(t, []string{"avatar_url", "id", "name", "sort_order"}, sortedMapKeys(member))
	}
}

func sortedMapKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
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
		Success bool             `json:"success"`
		Data    []map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	require.Len(t, response.Data, 2)
	assert.Equal(t, "Second", response.Data[0]["name"])
	assert.Equal(t, "First", response.Data[1]["name"])
	for _, category := range response.Data {
		assert.Equal(t, []string{"description", "id", "name", "sort_order"}, sortedMapKeys(category))
	}
}

func TestProjectPublicListRejectsInvalidCategoryID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	useProjectCategoryTestDB(t, "sqlite", "")

	for _, query := range []string{"category_id=abc", "category_id=0", "category_id=-1", "category_id="} {
		t.Run(query, func(t *testing.T) {
			recorder := performPublicProjectHandler(ListPublishedProjects, "/api/projects?"+query, 0, 0)
			assert.Equal(t, http.StatusBadRequest, recorder.Code)
			var response struct {
				Success    bool   `json:"success"`
				MessageKey string `json:"message_key"`
			}
			require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
			assert.False(t, response.Success)
			assert.Equal(t, ProjectInvalidCategoryIDMessage, response.MessageKey)
		})
	}
}
