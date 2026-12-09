package controller

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type projectCategoryResponse struct {
	Success    bool                  `json:"success"`
	Message    string                `json:"message"`
	MessageKey string                `json:"message_key"`
	Data       model.ProjectCategory `json:"data"`
}

type projectCategoryListResponse struct {
	Success bool                    `json:"success"`
	Data    []model.ProjectCategory `json:"data"`
}

func useProjectCategoryTestDB(t *testing.T, kind, dsn string) *gorm.DB {
	t.Helper()
	db, _ := newAuditTestDatabase(t, kind, dsn)
	db.Logger = logger.Default.LogMode(logger.Silent)
	previous := model.DB
	model.DB = db
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
		model.DB = previous
	})
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.ProjectCategory{}, &model.Project{}))
	return db
}

func callProjectCategoryHandler(t *testing.T, handler gin.HandlerFunc, method, path string, body any, id int) *httptest.ResponseRecorder {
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
	context.Set("role", common.RoleAdminUser)
	if id > 0 {
		context.Params = gin.Params{{Key: "id", Value: strconv.Itoa(id)}}
	}
	handler(context)
	return recorder
}

func TestProjectAdminProjectsAndOverview(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	owner := model.User{Username: "admin-project-owner", Password: "unused", DisplayName: "Owner"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Admin projects", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	projects := []model.Project{
		{OwnerId: owner.Id, CategoryId: category.Id, Title: "Published project", Summary: "S1", Description: "D1", PublicationStatus: model.ProjectPublicationStatusPublished, DevelopmentStatus: model.ProjectDevelopmentStatusRecruiting, LikeCount: 3, ViewCount: 10},
		{OwnerId: owner.Id, CategoryId: category.Id, Title: "Draft project", Summary: "S2", Description: "D2", PublicationStatus: model.ProjectPublicationStatusDraft, DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping, LikeCount: 2, ViewCount: 5},
		{OwnerId: owner.Id, CategoryId: category.Id, Title: "Unlisted project", Summary: "S3", Description: "D3", PublicationStatus: model.ProjectPublicationStatusUnlisted, DevelopmentStatus: model.ProjectDevelopmentStatusMaintained},
	}
	require.NoError(t, db.Create(&projects).Error)

	overviewRecorder := callProjectCategoryHandler(t, GetProjectAdminOverview, http.MethodGet, "/api/project/admin/overview", nil, 0)
	var overviewResponse struct {
		Success bool                       `json:"success"`
		Data    model.ProjectAdminOverview `json:"data"`
	}
	require.NoError(t, common.Unmarshal(overviewRecorder.Body.Bytes(), &overviewResponse), overviewRecorder.Body.String())
	require.True(t, overviewResponse.Success, overviewRecorder.Body.String())
	assert.Equal(t, int64(3), overviewResponse.Data.Total)
	assert.Equal(t, int64(1), overviewResponse.Data.Published)
	assert.Equal(t, int64(1), overviewResponse.Data.Draft)
	assert.Equal(t, int64(1), overviewResponse.Data.Unlisted)
	assert.Equal(t, int64(1), overviewResponse.Data.Recruiting)
	assert.Equal(t, int64(5), overviewResponse.Data.Likes)
	assert.Equal(t, int64(15), overviewResponse.Data.Views)

	listRecorder := callProjectCategoryHandler(t, ListAdminProjects, http.MethodGet, "/api/project/admin/projects?p=1&page_size=10&publication_status=draft", nil, 0)
	var listResponse struct {
		Success bool `json:"success"`
		Data    struct {
			Total int                    `json:"total"`
			Items []adminProjectResponse `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(listRecorder.Body.Bytes(), &listResponse), listRecorder.Body.String())
	require.True(t, listResponse.Success, listRecorder.Body.String())
	assert.Equal(t, 1, listResponse.Data.Total)
	require.Len(t, listResponse.Data.Items, 1)
	assert.Equal(t, "Draft project", listResponse.Data.Items[0].Title)
	require.NotNil(t, listResponse.Data.Items[0].Owner)
	assert.Equal(t, "Owner", listResponse.Data.Items[0].Owner.DisplayName)
}

func TestProjectCategoryCreateNormalizesName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")

	recorder := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{
		"name":        "  AI   Tools  ",
		"description": " Developer tools ",
		"sort_order":  3,
		"enabled":     true,
	}, 0)

	var response projectCategoryResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	assert.Equal(t, "AI Tools", response.Data.Name)
	assert.Equal(t, "Developer tools", response.Data.Description)
	assert.Equal(t, 3, response.Data.SortOrder)
	assert.True(t, response.Data.Enabled)

	var stored model.ProjectCategory
	require.NoError(t, db.First(&stored, response.Data.Id).Error)
	assert.Equal(t, "AI Tools", stored.Name)
}

func TestProjectCategoryCreateRejectsDuplicateNormalizedName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	useProjectCategoryTestDB(t, "sqlite", "")

	first := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{"name": "AI Tools"}, 0)
	require.Contains(t, first.Body.String(), `"success":true`)

	duplicate := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{"name": " AI   TOOLS "}, 0)
	var response projectCategoryResponse
	require.NoError(t, common.Unmarshal(duplicate.Body.Bytes(), &response), duplicate.Body.String())
	assert.False(t, response.Success)
	assert.Equal(t, ProjectCategoryNameExistsMessage, response.MessageKey)
}

func TestProjectCategoryListOrdersBySortOrderThenID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	categories := []model.ProjectCategory{
		{Name: "Last", SortOrder: 20, Enabled: true},
		{Name: "First", SortOrder: 10, Enabled: true},
		{Name: "Second", SortOrder: 10, Enabled: true},
	}
	require.NoError(t, db.Create(&categories).Error)

	recorder := callProjectCategoryHandler(t, GetProjectCategories, http.MethodGet, "/api/project/admin/categories", nil, 0)
	var response projectCategoryListResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	require.Len(t, response.Data, 3)
	assert.Equal(t, []string{"First", "Second", "Last"}, []string{response.Data[0].Name, response.Data[1].Name, response.Data[2].Name})
}

func TestProjectCategoryUpdateSupportsDisableWithoutRemovingProjects(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	category := model.ProjectCategory{Name: "Old Name", Description: "Old", SortOrder: 1, Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	owner := model.User{Username: "category-owner", Password: "hash", AffCode: "category-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Category project",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&project).Error)

	recorder := callProjectCategoryHandler(t, UpdateProjectCategory, http.MethodPut, "/api/project/admin/categories/"+strconv.Itoa(category.Id), map[string]any{
		"name":        " Updated   Name ",
		"description": " Updated description ",
		"sort_order":  9,
		"enabled":     false,
	}, category.Id)

	var response projectCategoryResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	assert.Equal(t, "Updated Name", response.Data.Name)
	assert.Equal(t, "Updated description", response.Data.Description)
	assert.Equal(t, 9, response.Data.SortOrder)
	assert.False(t, response.Data.Enabled)

	var storedProject model.Project
	require.NoError(t, db.First(&storedProject, project.Id).Error)
	assert.Equal(t, category.Id, storedProject.CategoryId)
}

func TestProjectCategoryUpdateRejectsDuplicateName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	categories := []model.ProjectCategory{{Name: "Tools", Enabled: true}, {Name: "Libraries", Enabled: true}}
	require.NoError(t, db.Create(&categories).Error)

	recorder := callProjectCategoryHandler(t, UpdateProjectCategory, http.MethodPut, "/api/project/admin/categories/"+strconv.Itoa(categories[1].Id), map[string]any{
		"name": " tools ",
	}, categories[1].Id)

	var response projectCategoryResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	assert.False(t, response.Success)
	assert.Equal(t, ProjectCategoryNameExistsMessage, response.MessageKey)
}

func TestProjectCategoryUpdateReturnsNotFoundWhenRowDisappears(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	category := model.ProjectCategory{Name: "Disappearing", Enabled: true}
	require.NoError(t, db.Create(&category).Error)

	callbackName := "project_category_delete_during_update"
	deleted := false
	require.NoError(t, db.Callback().Update().Before("gorm:update").Register(callbackName, func(tx *gorm.DB) {
		if deleted || tx.Statement.Table != "project_categories" {
			return
		}
		deleted = true
		require.NoError(t, tx.Exec("DELETE FROM project_categories WHERE id = ?", category.Id).Error)
	}))
	t.Cleanup(func() {
		require.NoError(t, db.Callback().Update().Remove(callbackName))
	})

	recorder := callProjectCategoryHandler(t, UpdateProjectCategory, http.MethodPut, "/api/project/admin/categories/"+strconv.Itoa(category.Id), map[string]any{
		"name": "Disappeared",
	}, category.Id)
	var response projectCategoryResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	assert.False(t, response.Success)
	assert.Equal(t, ProjectCategoryNotFoundMessage, response.MessageKey)
}

func TestProjectCategoryUpdateMapsDriverDuplicateConflict(t *testing.T) {
	db := useProjectCategoryTestDB(t, "sqlite", "")
	category := model.ProjectCategory{Name: "Original", Enabled: true}
	require.NoError(t, db.Create(&category).Error)

	callbackName := "project_category_insert_duplicate_during_update"
	inserted := false
	require.NoError(t, db.Callback().Update().Before("gorm:update").Register(callbackName, func(tx *gorm.DB) {
		if inserted || tx.Statement.Table != "project_categories" {
			return
		}
		inserted = true
		require.NoError(t, tx.Exec(
			"INSERT INTO project_categories (name, name_key, description, sort_order, enabled, created_at, updated_at) VALUES (?, ?, '', 0, ?, 1, 1)",
			"Target", model.ProjectCategoryNameKey("Target"), true,
		).Error)
	}))
	t.Cleanup(func() {
		require.NoError(t, db.Callback().Update().Remove(callbackName))
	})

	category.Name = "Target"
	assert.ErrorIs(t, model.UpdateProjectCategory(&category), model.ErrProjectCategoryNameExists)
}

func TestProjectCategoryDeleteRejectsCategoryWithProjects(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	category := model.ProjectCategory{Name: "In Use", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	owner := model.User{Username: "delete-owner", Password: "hash", AffCode: "delete-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Existing project",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&project).Error)

	recorder := callProjectCategoryHandler(t, DeleteProjectCategory, http.MethodDelete, "/api/project/admin/categories/"+strconv.Itoa(category.Id), nil, category.Id)
	var response projectCategoryResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	assert.False(t, response.Success)
	assert.Equal(t, ProjectCategoryInUseMessage, response.MessageKey)

	var stored model.ProjectCategory
	require.NoError(t, db.First(&stored, category.Id).Error)
}

func TestProjectCategoryDeleteAllowsRecreatingUnusedName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	category := model.ProjectCategory{Name: "Reusable", Enabled: true}
	require.NoError(t, db.Create(&category).Error)

	deleted := callProjectCategoryHandler(t, DeleteProjectCategory, http.MethodDelete, "/api/project/admin/categories/"+strconv.Itoa(category.Id), nil, category.Id)
	require.Contains(t, deleted.Body.String(), `"success":true`)
	assert.ErrorIs(t, db.First(&model.ProjectCategory{}, category.Id).Error, gorm.ErrRecordNotFound)
	assert.ErrorIs(t, db.Unscoped().First(&model.ProjectCategory{}, category.Id).Error, gorm.ErrRecordNotFound, "unused categories must be hard deleted")

	recreated := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{"name": "Reusable"}, 0)
	var response projectCategoryResponse
	require.NoError(t, common.Unmarshal(recreated.Body.Bytes(), &response), recreated.Body.String())
	require.True(t, response.Success, recreated.Body.String())
	assert.NotEqual(t, category.Id, response.Data.Id)
}

func TestProjectCategoryCreateRejectsEmptyNormalizedName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")

	recorder := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{"name": "   "}, 0)
	var response projectCategoryResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	assert.False(t, response.Success)
	assert.Equal(t, ProjectCategoryNameRequiredMessage, response.MessageKey)
	var count int64
	require.NoError(t, db.Model(&model.ProjectCategory{}).Count(&count).Error)
	assert.Zero(t, count)
}

func TestProjectCategoryDatabaseMatrix(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		kind string
		env  string
	}{
		{kind: "sqlite"},
		{kind: "mysql", env: "TEST_MYSQL_DSN"},
		{kind: "postgres", env: "TEST_POSTGRES_DSN"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			dsn := ""
			if tc.env != "" {
				dsn = os.Getenv(tc.env)
				if dsn == "" {
					t.Skip(tc.env + " is not configured")
				}
			}
			db := useProjectCategoryTestDB(t, tc.kind, dsn)

			created := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{
				"name":       " Matrix   Category ",
				"sort_order": 2,
			}, 0)
			var response projectCategoryResponse
			require.NoError(t, common.Unmarshal(created.Body.Bytes(), &response), created.Body.String())
			require.True(t, response.Success, created.Body.String())
			assert.Equal(t, "Matrix Category", response.Data.Name)
			categoryID := response.Data.Id

			duplicate := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{
				"name": "matrix CATEGORY",
			}, 0)
			require.NoError(t, common.Unmarshal(duplicate.Body.Bytes(), &response), duplicate.Body.String())
			assert.Equal(t, ProjectCategoryNameExistsMessage, response.MessageKey)

			fullWidthDuplicate := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{
				"name": "ＭＡＴＲＩＸ CATEGORY",
			}, 0)
			require.NoError(t, common.Unmarshal(fullWidthDuplicate.Body.Bytes(), &response), fullWidthDuplicate.Body.String())
			assert.Equal(t, ProjectCategoryNameExistsMessage, response.MessageKey)

			for _, name := range []string{"Cafe", "Café"} {
				accented := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{"name": name}, 0)
				require.NoError(t, common.Unmarshal(accented.Body.Bytes(), &response), accented.Body.String())
				require.True(t, response.Success, accented.Body.String())
			}

			unicodeName := strings.Repeat("\u0390", 80)
			unicodeCategory := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{"name": unicodeName}, 0)
			require.NoError(t, common.Unmarshal(unicodeCategory.Body.Bytes(), &response), unicodeCategory.Body.String())
			require.True(t, response.Success, unicodeCategory.Body.String())
			var storedUnicodeCategory model.ProjectCategory
			require.NoError(t, db.First(&storedUnicodeCategory, response.Data.Id).Error)
			assert.Equal(t, unicodeName, storedUnicodeCategory.Name)
			assert.Len(t, storedUnicodeCategory.NameKey, 64)

			other := model.ProjectCategory{Name: "Matrix Libraries", Enabled: true}
			require.NoError(t, db.Create(&other).Error)
			duplicateUpdate := callProjectCategoryHandler(t, UpdateProjectCategory, http.MethodPut, "/api/project/admin/categories/"+strconv.Itoa(other.Id), map[string]any{
				"name": " matrix   category ",
			}, other.Id)
			require.NoError(t, common.Unmarshal(duplicateUpdate.Body.Bytes(), &response), duplicateUpdate.Body.String())
			assert.Equal(t, ProjectCategoryNameExistsMessage, response.MessageKey)

			updated := callProjectCategoryHandler(t, UpdateProjectCategory, http.MethodPut, "/api/project/admin/categories/"+strconv.Itoa(categoryID), map[string]any{
				"name":       "Matrix Category",
				"sort_order": 4,
				"enabled":    false,
			}, categoryID)
			require.Contains(t, updated.Body.String(), `"success":true`, updated.Body.String())

			owner := model.User{Username: "matrix-category-owner", Password: "hash", AffCode: "matrix-category-owner-aff"}
			require.NoError(t, db.Create(&owner).Error)
			project := model.Project{
				OwnerId:           owner.Id,
				CategoryId:        categoryID,
				Title:             "Matrix category project",
				PublicationStatus: model.ProjectPublicationStatusDraft,
				DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
			}
			require.NoError(t, db.Create(&project).Error)
			inUse := callProjectCategoryHandler(t, DeleteProjectCategory, http.MethodDelete, "/api/project/admin/categories/"+strconv.Itoa(categoryID), nil, categoryID)
			require.NoError(t, common.Unmarshal(inUse.Body.Bytes(), &response), inUse.Body.String())
			assert.Equal(t, ProjectCategoryInUseMessage, response.MessageKey)

			require.NoError(t, db.Unscoped().Delete(&project).Error)
			deleted := callProjectCategoryHandler(t, DeleteProjectCategory, http.MethodDelete, "/api/project/admin/categories/"+strconv.Itoa(categoryID), nil, categoryID)
			require.Contains(t, deleted.Body.String(), `"success":true`, deleted.Body.String())
			recreated := callProjectCategoryHandler(t, CreateProjectCategory, http.MethodPost, "/api/project/admin/categories", map[string]any{"name": "Matrix Category"}, 0)
			require.Contains(t, recreated.Body.String(), `"success":true`, recreated.Body.String())
		})
	}
}
