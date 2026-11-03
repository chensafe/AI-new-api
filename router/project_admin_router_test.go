package router

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestProjectCategoryAdminRouteAuthentication(t *testing.T) {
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
	for _, tc := range []struct {
		name        string
		token       string
		wantStatus  int
		wantSuccess bool
	}{
		{name: "unauthenticated", wantStatus: http.StatusUnauthorized},
		{name: "ordinary user", token: ordinarySession.AccessToken, wantStatus: http.StatusForbidden},
		{name: "admin", token: adminSession.AccessToken, wantStatus: http.StatusOK, wantSuccess: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/project/admin/categories", nil)
			if tc.token != "" {
				request.Header.Set("Authorization", "Bearer "+tc.token)
			}
			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, request)

			assert.Equal(t, tc.wantStatus, recorder.Code)
			if tc.token != "" && tc.wantStatus == http.StatusOK {
				var response struct {
					Success bool `json:"success"`
				}
				require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
				assert.Equal(t, tc.wantSuccess, response.Success)
			}
		})
	}
}
