package router

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/service/authz"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// accessTokenExemptRoutes are /api routes that never reach dashboard
// authentication, so a personal access token has no rule to satisfy there.
var accessTokenExemptRoutes = []string{
	// Anonymous pages and setup.
	"GET /api/setup",
	"POST /api/setup",
	"GET /api/status",
	"GET /api/uptime/status",
	"GET /api/notice",
	"GET /api/user-agreement",
	"GET /api/privacy-policy",
	"GET /api/about",
	"GET /api/home_page_content",
	"GET /api/ratio_config",

	// Anonymous account entry points.
	"GET /api/verification",
	"GET /api/reset_password",
	"POST /api/user/reset",
	"POST /api/user/register",
	"GET /api/user/login/encryption-key",
	"POST /api/user/login",
	"POST /api/user/login/student",
	"POST /api/user/login/2fa",
	"POST /api/user/login/verify",
	"POST /api/user/login/passkey/begin",
	"POST /api/user/login/passkey/finish",
	"POST /api/user/passkey/login/begin",
	"POST /api/user/passkey/login/finish",
	"GET /api/oauth/wechat",
	"GET /api/oauth/telegram/login",
	"GET /api/oauth/telegram/bind/:flow_token",

	// Browser session cookie endpoints.
	"POST /api/user/auth/refresh",
	"POST /api/user/auth/logout",

	// Payment callbacks.
	"POST /api/stripe/webhook",
	"POST /api/creem/webhook",
	"POST /api/waffo/webhook",
	"POST /api/waffo-pancake/webhook/:env",
	"GET /api/user/epay/notify",
	"POST /api/user/epay/notify",
	"GET /api/subscription/epay/notify",
	"POST /api/subscription/epay/notify",
	"GET /api/subscription/epay/return",
	"POST /api/subscription/epay/return",

	// API key authentication (TokenAuthReadOnly).
	"GET /api/usage/token/",
	"GET /api/log/token",
}

// accessTokenHelperRoutes are declared through handlePermissionRoute outside
// channelPermissionRoutes.
var accessTokenHelperRoutes = map[string]authz.Permission{
	"GET /api/task_plugin_options":      authz.TaskPluginBind,
	"GET /api/audit":                    authz.AuditRead,
	"GET /api/request_plugin/instances": authz.TaskPluginBind,
}

func newAccessTokenScopeTestEngine(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	// A permission route that is also in the static table panics here.
	require.NotPanics(t, func() {
		SetApiRouter(engine)
		SetDashboardRouter(engine)
		SetRelayRouter(engine)
		SetTaskPluginProtocolRouter(engine)
		SetVideoRouter(engine)
		SetTaskRouter(engine)
	})
	return engine
}

func withProjectRouterHeaderNav(t *testing.T, raw string) {
	t.Helper()
	common.OptionMapRWMutex.Lock()
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	previous, hadPrevious := common.OptionMap["HeaderNavModules"]
	common.OptionMap["HeaderNavModules"] = raw
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		defer common.OptionMapRWMutex.Unlock()
		if hadPrevious {
			common.OptionMap["HeaderNavModules"] = previous
			return
		}
		delete(common.OptionMap, "HeaderNavModules")
	})
}

func setupProjectRouteTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "project-public-router.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	previousDB, previousLogDB := model.DB, model.LOG_DB
	previousMain, previousLog := common.MainDatabaseType(), common.LogDatabaseType()
	previousRedis := common.RedisEnabled
	model.DB, model.LOG_DB = db, db
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	common.RedisEnabled = false
	t.Cleanup(func() {
		model.DB, model.LOG_DB = previousDB, previousLogDB
		common.SetDatabaseTypes(previousMain, previousLog)
		common.RedisEnabled = previousRedis
		require.NoError(t, sqlDB.Close())
	})
	require.NoError(t, db.AutoMigrate(
		&model.User{},
		&model.UserSession{},
		&model.AuditLog{},
		&model.Option{},
		&model.ProjectCategory{},
		&model.Project{},
		&model.ProjectMember{},
		&model.ProjectImage{},
		&model.ProjectImageUpload{},
		&model.ProjectLike{},
	))
	return db
}

func TestProjectPublicRoutesModuleGate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupProjectRouteTestDB(t)
	owner := model.User{
		Username: "project-route-owner", Password: "unused", DisplayName: "Project Owner",
		Role: common.RoleCommonUser, Status: common.UserStatusEnabled, Group: "default",
		AuthVersion: 1, AffCode: "project-route-owner-aff",
	}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Route Tools", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId: owner.Id, CategoryId: category.Id, Title: "Route Project", Summary: "Route summary",
		Description: "Route description", PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&project).Error)
	session, err := service.CreateLoginSession(owner.Id, "password", "127.0.0.1", "project-route-test")
	require.NoError(t, err)
	engine := newAccessTokenScopeTestEngine(t)
	paths := []string{
		"/api/projects",
		"/api/projects/" + strconv.Itoa(project.Id),
		"/api/project-categories",
	}
	perform := func(t *testing.T, path, token string) int {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, path, nil)
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, request)
		return recorder.Code
	}

	t.Run("public", func(t *testing.T) {
		withProjectRouterHeaderNav(t, `{"projects":{"enabled":true,"requireAuth":false}}`)
		for _, path := range paths {
			assert.Equal(t, http.StatusOK, perform(t, path, ""), path)
		}
	})

	t.Run("require auth", func(t *testing.T) {
		withProjectRouterHeaderNav(t, `{"projects":{"enabled":true,"requireAuth":true}}`)
		for _, path := range paths {
			assert.Equal(t, http.StatusUnauthorized, perform(t, path, ""), path)
			assert.Equal(t, http.StatusOK, perform(t, path, session.AccessToken), path)
		}
	})

	t.Run("disabled", func(t *testing.T) {
		withProjectRouterHeaderNav(t, `{"projects":{"enabled":false,"requireAuth":false}}`)
		for _, path := range paths {
			assert.Equal(t, http.StatusForbidden, perform(t, path, ""), path)
			assert.Equal(t, http.StatusForbidden, perform(t, path, session.AccessToken), path)
		}
	})
}

func TestProjectMutationRoutesAuthorization(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupProjectRouteTestDB(t)
	owner := model.User{
		Username: "project-route-owner-auth", Password: "unused", DisplayName: "Project Route Owner",
		StudentId: "route-owner-student", Role: common.RoleCommonUser, Status: common.UserStatusEnabled,
		Group: "default", AuthVersion: 1, AffCode: "project-route-owner-auth-aff",
	}
	other := model.User{
		Username: "project-route-other-auth", Password: "unused", DisplayName: "Project Route Other",
		Role: common.RoleCommonUser, Status: common.UserStatusEnabled, Group: "default",
		AuthVersion: 1, AffCode: "project-route-other-auth-aff",
	}
	admin := model.User{
		Username: "project-route-admin-auth", Password: "unused", DisplayName: "Project Route Admin",
		Role: common.RoleAdminUser, Status: common.UserStatusEnabled, Group: "default",
		AuthVersion: 1, AffCode: "project-route-admin-auth-aff",
	}
	require.NoError(t, db.Create(&owner).Error)
	require.NoError(t, db.Create(&other).Error)
	require.NoError(t, db.Create(&admin).Error)
	category := model.ProjectCategory{Name: "Route Mutation", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	ownerProject := model.Project{
		OwnerId: owner.Id, CategoryId: category.Id, Title: "Owner Route Project",
		Summary: "Owner route summary", Description: "Owner route description",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&ownerProject).Error)
	ownerMutationProject := model.Project{
		OwnerId: owner.Id, CategoryId: category.Id, Title: "Owner Mutation Project",
		Summary: "Owner mutation summary", Description: "Owner mutation description",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&ownerMutationProject).Error)
	ownerSession, err := service.CreateLoginSession(owner.Id, "password", "127.0.0.1", "project-route-owner")
	require.NoError(t, err)
	otherSession, err := service.CreateLoginSession(other.Id, "password", "127.0.0.1", "project-route-other")
	require.NoError(t, err)
	adminSession, err := service.CreateLoginSession(admin.Id, "password", "127.0.0.1", "project-route-admin")
	require.NoError(t, err)
	engine := newAccessTokenScopeTestEngine(t)

	perform := func(method, path string, body any, token string) *httptest.ResponseRecorder {
		t.Helper()
		var requestBody []byte
		var err error
		if body != nil {
			requestBody, err = common.Marshal(body)
			require.NoError(t, err)
		}
		request := httptest.NewRequest(method, path, bytes.NewReader(requestBody))
		request.Header.Set("Content-Type", "application/json")
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, request)
		return recorder
	}
	decode := func(recorder *httptest.ResponseRecorder) map[string]any {
		t.Helper()
		var response map[string]any
		require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
		return response
	}
	projectBody := func(title string) map[string]any {
		return map[string]any{
			"category_id":        category.Id,
			"title":              title,
			"summary":            "Route summary",
			"description":        "Route description",
			"publication_status": model.ProjectPublicationStatusDraft,
			"development_status": model.ProjectDevelopmentStatusDeveloping,
		}
	}

	t.Run("anonymous", func(t *testing.T) {
		for _, request := range []struct {
			method string
			path   string
			body   any
		}{
			{method: http.MethodGet, path: "/api/projects/mine"},
			{method: http.MethodGet, path: "/api/projects/invitations"},
			{method: http.MethodPost, path: "/api/projects/invitations/1/accept"},
			{method: http.MethodDelete, path: "/api/projects/invitations/1"},
			{method: http.MethodPost, path: "/api/projects", body: projectBody("Anonymous Project")},
			{method: http.MethodPatch, path: "/api/projects/" + strconv.Itoa(ownerProject.Id), body: projectBody("Anonymous Patch")},
			{method: http.MethodDelete, path: "/api/projects/" + strconv.Itoa(ownerProject.Id)},
		} {
			recorder := perform(request.method, request.path, request.body, "")
			assert.Equal(t, http.StatusUnauthorized, recorder.Code, request.method+" "+request.path)
		}
	})

	t.Run("ordinary non-owner", func(t *testing.T) {
		mine := perform(http.MethodGet, "/api/projects/mine", nil, otherSession.AccessToken)
		require.Equal(t, http.StatusOK, mine.Code, mine.Body.String())
		mineResponse := decode(mine)
		require.Equal(t, true, mineResponse["success"])

		create := perform(http.MethodPost, "/api/projects", projectBody("Other Created Project"), otherSession.AccessToken)
		require.Equal(t, http.StatusOK, create.Code, create.Body.String())
		require.Equal(t, true, decode(create)["success"])

		update := perform(http.MethodPatch, "/api/projects/"+strconv.Itoa(ownerProject.Id), projectBody("Forbidden Patch"), otherSession.AccessToken)
		require.Equal(t, http.StatusOK, update.Code, update.Body.String())
		updateResponse := decode(update)
		assert.Equal(t, false, updateResponse["success"])
		assert.Equal(t, controller.ProjectForbiddenMessage, updateResponse["message_key"])

		deleteResponse := decode(perform(http.MethodDelete, "/api/projects/"+strconv.Itoa(ownerProject.Id), nil, otherSession.AccessToken))
		assert.Equal(t, false, deleteResponse["success"])
		assert.Equal(t, controller.ProjectForbiddenMessage, deleteResponse["message_key"])
	})

	t.Run("owner", func(t *testing.T) {
		mine := perform(http.MethodGet, "/api/projects/mine", nil, ownerSession.AccessToken)
		require.Equal(t, http.StatusOK, mine.Code, mine.Body.String())
		mineResponse := decode(mine)
		require.Equal(t, true, mineResponse["success"])

		create := perform(http.MethodPost, "/api/projects", projectBody("Owner Created Project"), ownerSession.AccessToken)
		require.Equal(t, http.StatusOK, create.Code, create.Body.String())
		createResponse := decode(create)
		require.Equal(t, true, createResponse["success"])

		update := perform(http.MethodPatch, "/api/projects/"+strconv.Itoa(ownerMutationProject.Id), projectBody("Owner Updated Project"), ownerSession.AccessToken)
		updateResponse := decode(update)
		require.Equal(t, true, updateResponse["success"], update.Body.String())

		deleteResponse := decode(perform(http.MethodDelete, "/api/projects/"+strconv.Itoa(ownerMutationProject.Id), nil, ownerSession.AccessToken))
		assert.Equal(t, true, deleteResponse["success"])
	})

	t.Run("module disabled", func(t *testing.T) {
		withProjectRouterHeaderNav(t, `{"projects":{"enabled":false,"requireAuth":false}}`)
		for _, request := range []struct {
			method string
			path   string
			body   any
		}{
			{method: http.MethodGet, path: "/api/projects/mine"},
			{method: http.MethodGet, path: "/api/projects/invitations"},
			{method: http.MethodPost, path: "/api/projects/invitations/1/accept"},
			{method: http.MethodDelete, path: "/api/projects/invitations/1"},
			{method: http.MethodPost, path: "/api/projects", body: projectBody("Disabled Project")},
			{method: http.MethodPatch, path: "/api/projects/" + strconv.Itoa(ownerProject.Id), body: projectBody("Disabled Patch")},
			{method: http.MethodDelete, path: "/api/projects/" + strconv.Itoa(ownerProject.Id)},
		} {
			recorder := perform(request.method, request.path, request.body, ownerSession.AccessToken)
			assert.Equal(t, http.StatusForbidden, recorder.Code, request.method+" "+request.path)
		}
	})

	t.Run("admin cross-owner", func(t *testing.T) {
		mine := perform(http.MethodGet, "/api/projects/mine", nil, adminSession.AccessToken)
		require.Equal(t, http.StatusOK, mine.Code, mine.Body.String())
		require.Equal(t, true, decode(mine)["success"])

		create := perform(http.MethodPost, "/api/projects", projectBody("Admin Created Project"), adminSession.AccessToken)
		createResponse := decode(create)
		require.Equal(t, true, createResponse["success"], create.Body.String())

		update := perform(http.MethodPatch, "/api/projects/"+strconv.Itoa(ownerProject.Id), projectBody("Admin Updated Project"), adminSession.AccessToken)
		updateResponse := decode(update)
		require.Equal(t, true, updateResponse["success"], update.Body.String())

		deleteResponse := decode(perform(http.MethodDelete, "/api/projects/"+strconv.Itoa(ownerProject.Id), nil, adminSession.AccessToken))
		assert.Equal(t, true, deleteResponse["success"])
	})
}

func TestProjectInteractionRoutesAuthorizationAndModuleGate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupProjectRouteTestDB(t)
	user := model.User{
		Username: "project-interaction-user", Password: "unused", Role: common.RoleCommonUser,
		Status: common.UserStatusEnabled, Group: "default", AuthVersion: 1, AffCode: "project-interaction-user-aff",
	}
	require.NoError(t, db.Create(&user).Error)
	category := model.ProjectCategory{Name: "Interaction Routes", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId: user.Id, CategoryId: category.Id, Title: "Interaction Route Project",
		Summary: "Interaction route summary", Description: "Interaction route description",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&project).Error)
	session, err := service.CreateLoginSession(user.Id, "password", "127.0.0.1", "project-interaction-route")
	require.NoError(t, err)
	engine := newAccessTokenScopeTestEngine(t)

	perform := func(method, path, token string) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, path, nil)
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, request)
		return recorder
	}

	path := "/api/projects/" + strconv.Itoa(project.Id) + "/like"
	withProjectRouterHeaderNav(t, "")
	assert.Equal(t, http.StatusUnauthorized, perform(http.MethodPost, path, "").Code)
	liked := perform(http.MethodPost, path, session.AccessToken)
	require.Equal(t, http.StatusOK, liked.Code, liked.Body.String())
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			Liked     bool  `json:"liked"`
			LikeCount int64 `json:"like_count"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(liked.Body.Bytes(), &response), liked.Body.String())
	assert.True(t, response.Success)
	assert.True(t, response.Data.Liked)
	assert.Equal(t, int64(1), response.Data.LikeCount)

	withProjectRouterHeaderNav(t, `{"projects":{"enabled":false}}`)
	assert.Equal(t, http.StatusForbidden, perform(http.MethodPost, path, session.AccessToken).Code)
	assert.Equal(t, http.StatusForbidden, perform(http.MethodDelete, path, session.AccessToken).Code)
}

func TestProjectImageRoutesAuthorizationServingAndModuleGate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupProjectRouteTestDB(t)
	user := model.User{
		Username: "project-image-user", Password: "unused", Role: common.RoleCommonUser,
		Status: common.UserStatusEnabled, Group: "default", AuthVersion: 1, AffCode: "project-image-user-aff",
	}
	require.NoError(t, db.Create(&user).Error)
	session, err := service.CreateLoginSession(user.Id, "password", "127.0.0.1", "project-image-route")
	require.NoError(t, err)
	t.Setenv("PROJECT_IMAGE_DIR", t.TempDir())
	engine := newAccessTokenScopeTestEngine(t)

	var imageBody bytes.Buffer
	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	source.Set(0, 0, color.RGBA{B: 255, A: 255})
	require.NoError(t, png.Encode(&imageBody, source))
	imageData := imageBody.Bytes()
	multipartBody := func() ([]byte, string) {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		part, err := writer.CreateFormFile("file", "screenshot.png")
		require.NoError(t, err)
		_, err = part.Write(imageData)
		require.NoError(t, err)
		require.NoError(t, writer.Close())
		return body.Bytes(), writer.FormDataContentType()
	}
	performUpload := func(token string) *httptest.ResponseRecorder {
		t.Helper()
		body, contentType := multipartBody()
		request := httptest.NewRequest(http.MethodPost, "/api/projects/images", bytes.NewReader(body))
		request.Header.Set("Content-Type", contentType)
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, request)
		return recorder
	}
	performGet := func(imageURL string) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, imageURL, nil)
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, request)
		return recorder
	}

	withProjectRouterHeaderNav(t, `{"projects":{"enabled":true,"requireAuth":false}}`)
	assert.Equal(t, http.StatusUnauthorized, performUpload("").Code)

	withProjectRouterHeaderNav(t, `{"projects":{"enabled":false}}`)
	assert.Equal(t, http.StatusForbidden, performUpload(session.AccessToken).Code)

	withProjectRouterHeaderNav(t, `{"projects":{"enabled":true,"requireAuth":false}}`)
	uploaded := performUpload(session.AccessToken)
	require.Equal(t, http.StatusOK, uploaded.Code, uploaded.Body.String())
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			Url string `json:"url"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(uploaded.Body.Bytes(), &response), uploaded.Body.String())
	require.True(t, response.Success)
	require.NotEmpty(t, response.Data.Url)

	served := performGet(response.Data.Url)
	require.Equal(t, http.StatusOK, served.Code, served.Body.String())
	assert.Equal(t, "image/png", served.Header().Get("Content-Type"))
	assert.Equal(t, imageData, served.Body.Bytes())

	withProjectRouterHeaderNav(t, `{"projects":{"enabled":false}}`)
	assert.Equal(t, http.StatusForbidden, performGet(response.Data.Url).Code)
}

func TestProjectCategoryAdminRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "project-admin-router.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	previousDB, previousLogDB := model.DB, model.LOG_DB
	previousMain, previousLog := common.MainDatabaseType(), common.LogDatabaseType()
	previousRedis := common.RedisEnabled
	model.DB, model.LOG_DB = db, db
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	common.RedisEnabled = false
	t.Cleanup(func() {
		model.DB, model.LOG_DB = previousDB, previousLogDB
		common.SetDatabaseTypes(previousMain, previousLog)
		common.RedisEnabled = previousRedis
		require.NoError(t, sqlDB.Close())
	})

	require.NoError(t, db.AutoMigrate(
		&model.User{},
		&model.UserSession{},
		&model.AuditLog{},
		&model.Option{},
		&model.ProjectCategory{},
		&model.Project{},
	))
	ordinary := model.User{
		Username: "project-router-user", Password: "unused", Role: common.RoleCommonUser,
		Status: common.UserStatusEnabled, Group: "default", AuthVersion: 1, AffCode: "project-router-user-aff",
	}
	admin := model.User{
		Username: "project-router-admin", Password: "unused", Role: common.RoleAdminUser,
		Status: common.UserStatusEnabled, Group: "default", AuthVersion: 1, AffCode: "project-router-admin-aff",
	}
	require.NoError(t, db.Create(&ordinary).Error)
	require.NoError(t, db.Create(&admin).Error)
	ordinarySession, err := service.CreateLoginSession(ordinary.Id, "password", "127.0.0.1", "project-router-test")
	require.NoError(t, err)
	adminSession, err := service.CreateLoginSession(admin.Id, "password", "127.0.0.1", "project-router-test")
	require.NoError(t, err)
	engine := newAccessTokenScopeTestEngine(t)

	for _, methodCase := range []struct {
		method string
		body   any
	}{
		{method: http.MethodGet},
		{method: http.MethodPost, body: map[string]any{"name": "Route POST Created"}},
		{method: http.MethodPut, body: map[string]any{"name": "Route PUT Updated"}},
		{method: http.MethodDelete},
	} {
		t.Run(methodCase.method, func(t *testing.T) {
			path := "/api/project/admin/categories"
			if methodCase.method == http.MethodPut || methodCase.method == http.MethodDelete {
				category := model.ProjectCategory{Name: "Route " + methodCase.method + " Target", Enabled: true}
				require.NoError(t, db.Create(&category).Error)
				path += "/" + strconv.Itoa(category.Id)
			}

			for _, authCase := range []struct {
				name       string
				token      string
				wantStatus int
			}{
				{name: "unauthenticated", wantStatus: http.StatusUnauthorized},
				{name: "ordinary user", token: ordinarySession.AccessToken, wantStatus: http.StatusForbidden},
				{name: "admin", token: adminSession.AccessToken, wantStatus: http.StatusOK},
			} {
				t.Run(authCase.name, func(t *testing.T) {
					var body []byte
					if methodCase.body != nil {
						body, err = common.Marshal(methodCase.body)
						require.NoError(t, err)
					}
					request := httptest.NewRequest(methodCase.method, path, strings.NewReader(string(body)))
					request.Header.Set("Content-Type", "application/json")
					if authCase.token != "" {
						request.Header.Set("Authorization", "Bearer "+authCase.token)
					}
					recorder := httptest.NewRecorder()
					engine.ServeHTTP(recorder, request)

					assert.Equal(t, authCase.wantStatus, recorder.Code)
					if authCase.wantStatus == http.StatusOK {
						var response struct {
							Success bool `json:"success"`
						}
						require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
						assert.True(t, response.Success)
					}
				})
			}
		})
	}
}

func TestUpstreamRoutesRemainRegistered(t *testing.T) {
	engine := newAccessTokenScopeTestEngine(t)
	registered := map[string]bool{}
	for _, route := range engine.Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	for _, key := range []string{
		"GET /api/request_plugin/instances",
		"PUT /api/request_plugin/instances",
		"POST /api/request_plugin/dry_run",
		"GET /api/system-info/sync",
		"GET /api/data/perf-metrics/summary",
		"GET /api/models/square_usage",
	} {
		assert.True(t, registered[key], "upstream route %s must remain registered", key)
	}
}
func TestAccessTokenRouteRulesCoverEveryDashboardRoute(t *testing.T) {
	engine := newAccessTokenScopeTestEngine(t)
	exempt := map[string]bool{}
	for _, key := range accessTokenExemptRoutes {
		exempt[key] = true
	}
	registered := map[string]bool{}
	panel := map[string]bool{}
	for _, route := range engine.Routes() {
		if !strings.HasPrefix(route.Path, "/api/") && !strings.HasPrefix(route.Path, "/pg/") {
			continue
		}
		key := route.Method + " " + route.Path
		registered[key] = true
		if !exempt[key] {
			panel[key] = true
		}
	}
	for _, key := range accessTokenExemptRoutes {
		assert.True(t, registered[key], "exempt route %s is no longer registered", key)
	}

	declared := map[string]int{}
	for _, key := range middleware.AccessTokenRouteRuleKeys() {
		declared[key]++
	}
	for key := range panel {
		assert.Equal(t, 1, declared[key], "panel route %s must be declared exactly once", key)
	}
	for key := range declared {
		assert.True(t, panel[key], "declared route %s is not a registered panel route", key)
	}

	permissionRoutes := map[string]authz.Permission{}
	for _, route := range channelPermissionRoutes {
		permissionRoutes[route.method+" "+joinPaths("/api/channel", route.path)] = route.permission
	}
	for key, permission := range accessTokenHelperRoutes {
		permissionRoutes[key] = permission
	}
	for key, permission := range permissionRoutes {
		rule, ok := middleware.AccessTokenRouteRule(key)
		require.True(t, ok, key)
		assert.Equal(t, "scope", rule.Kind(), key)
		assert.Equal(t, service.AccessTokenScopeOf(permission), rule.Scope(), key)
	}
}

func TestAccessTokenCatalogCoversEveryPermission(t *testing.T) {
	catalog := service.AccessTokenCatalog(1, common.RoleRootUser)
	scopes := map[string]bool{}
	resources := map[string]int{}
	for _, group := range catalog {
		for _, resource := range group.Resources {
			resources[resource.Resource]++
			for _, action := range resource.Actions {
				scopes[resource.Resource+":"+action.Action] = true
			}
		}
	}
	for _, permission := range authz.AllPermissions() {
		assert.True(t, scopes[service.AccessTokenScopeOf(permission)], "root catalog lacks %s", service.AccessTokenScopeOf(permission))
	}
	for resource, count := range resources {
		assert.Equal(t, 1, count, "resource %s appears in more than one catalog entry", resource)
	}
}

func TestAccessTokenVerificationScopesAreAllListed(t *testing.T) {
	files, err := filepath.Glob("../service/*.go")
	require.NoError(t, err)
	fileSet := token.NewFileSet()
	var scopes []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fileSet, file, nil, 0)
		require.NoError(t, err)
		for _, declaration := range parsed.Decls {
			general, ok := declaration.(*ast.GenDecl)
			if !ok || general.Tok != token.CONST {
				continue
			}
			for _, spec := range general.Specs {
				value := spec.(*ast.ValueSpec)
				for i, name := range value.Names {
					if !strings.HasPrefix(name.Name, "VerificationScope") || i >= len(value.Values) {
						continue
					}
					literal, ok := value.Values[i].(*ast.BasicLit)
					require.True(t, ok, name.Name)
					scope, err := strconv.Unquote(literal.Value)
					require.NoError(t, err)
					scopes = append(scopes, scope)
				}
			}
		}
	}
	require.NotEmpty(t, scopes)
	for _, scope := range scopes {
		_, listed := service.AccessTokenVerificationScope(scope)
		assert.True(t, listed, "verification scope %s has no access token rule", scope)
	}
}

func TestUserGroupsEndpointRequiresAuthentication(t *testing.T) {
	engine := newAccessTokenScopeTestEngine(t)
	request := httptest.NewRequest(http.MethodGet, "/api/user/groups", nil)
	response := httptest.NewRecorder()

	engine.ServeHTTP(response, request)

	assert.Equal(t, http.StatusUnauthorized, response.Code)
	assert.Contains(t, response.Body.String(), "AUTH_UNAUTHORIZED")
	assert.Contains(t, response.Header().Get("Cache-Control"), "no-store")
}
