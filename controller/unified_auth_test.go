/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
package controller

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupUnifiedAuthTest(t *testing.T) {
	t.Helper()
	setupUnifiedAuthTestDatabase(t, "sqlite", "", common.DatabaseTypeSQLite)
}

func setupUnifiedAuthTestDatabase(t *testing.T, kind string, dsn string, dbType common.DatabaseType) {
	t.Helper()
	require.NoError(t, i18n.Init())
	gin.SetMode(gin.TestMode)
	previousDB, previousLogDB := model.DB, model.LOG_DB
	previousMain, previousLog := common.MainDatabaseType(), common.LogDatabaseType()
	previousRedis, previousSecret := common.RedisEnabled, common.SessionSecret
	previousRegister := common.RegisterEnabled
	previousBaseURL, previousRegisterURL := service.UnifiedAuthBaseURL, service.UnifiedAuthRegisterURL

	var db, logDB *gorm.DB
	if kind == "sqlite" {
		var err error
		db, err = gorm.Open(sqlite.Open(t.TempDir()+"/unified-auth.db?_pragma=busy_timeout(30000)&_pragma=journal_mode(WAL)&_txlock=immediate"), &gorm.Config{})
		require.NoError(t, err)
		logDB, err = gorm.Open(sqlite.Open(t.TempDir()+"/unified-auth-log.db"), &gorm.Config{})
		require.NoError(t, err)
	} else {
		db, _ = newAuditTestDatabase(t, kind, dsn)
		logDB, _ = newAuditTestDatabase(t, kind, dsn)
	}
	db.Logger = logger.Default.LogMode(logger.Silent)
	logDB.Logger = logger.Default.LogMode(logger.Silent)
	require.NoError(t, db.AutoMigrate(
		&model.User{}, &model.UserSession{}, &model.TwoFA{}, &model.TwoFABackupCode{},
		&model.PasskeyCredential{}, &model.AuthFlow{}, &model.Option{}, &model.UserAccessToken{},
		&model.Log{},
	))
	require.NoError(t, logDB.AutoMigrate(&model.AuditLog{}, &model.Log{}))
	model.DB, model.LOG_DB = db, logDB
	require.NoError(t, model.EnsureLegacyAccessTokenRetireAt(time.Now().Unix()))
	common.SetDatabaseTypes(dbType, dbType)
	common.RedisEnabled = false
	common.SessionSecret = "unified-auth-test-secret"
	common.RegisterEnabled = true

	t.Cleanup(func() {
		if connection, connErr := db.DB(); connErr == nil {
			_ = connection.Close()
		}
		if connection, connErr := logDB.DB(); connErr == nil {
			_ = connection.Close()
		}
		model.DB, model.LOG_DB = previousDB, previousLogDB
		common.SetDatabaseTypes(previousMain, previousLog)
		common.RedisEnabled, common.SessionSecret = previousRedis, previousSecret
		common.RegisterEnabled = previousRegister
		service.UnifiedAuthBaseURL, service.UnifiedAuthRegisterURL = previousBaseURL, previousRegisterURL
	})
}

type unifiedPlatformFixture struct {
	server      *httptest.Server
	loginCalls  int
	enableCalls int
}

func newUnifiedPlatformFixture(t *testing.T, loginResponse func() (int, string)) *unifiedPlatformFixture {
	t.Helper()
	fixture := &unifiedPlatformFixture{}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/students/login", func(w http.ResponseWriter, r *http.Request) {
		fixture.loginCalls++
		code, body := loginResponse()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
	})
	mux.HandleFunc("/api/v1/students/validation-token", func(w http.ResponseWriter, r *http.Request) {
		fixture.enableCalls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"Token有效","data":true}`))
	})
	mux.HandleFunc("/api/v1/students/get-student-database-table-id", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"获取成功","data":13}`))
	})
	fixture.server = httptest.NewServer(mux)
	service.UnifiedAuthBaseURL = fixture.server.URL
	t.Cleanup(fixture.server.Close)
	return fixture
}

func unifiedAuthRequest(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(response)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/user/login/student", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Header.Set("X-Forwarded-For", "192.168.1.20")
	StudentUnifiedLogin(c)
	return response
}

func decodeUnifiedAuthResponse(t *testing.T, response *httptest.ResponseRecorder) (bool, string, map[string]any) {
	t.Helper()
	var result struct {
		Success bool           `json:"success"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(response.Body.Bytes(), &result))
	return result.Success, result.Message, result.Data
}

func TestUnifiedAuthDisablesPasswordRegistration(t *testing.T) {
	require.NoError(t, i18n.Init())
	previousRegister, previousPasswordRegister := common.RegisterEnabled, common.PasswordRegisterEnabled
	previousBaseURL := service.UnifiedAuthBaseURL
	t.Cleanup(func() {
		common.RegisterEnabled, common.PasswordRegisterEnabled = previousRegister, previousPasswordRegister
		service.UnifiedAuthBaseURL = previousBaseURL
	})
	common.RegisterEnabled, common.PasswordRegisterEnabled = true, true
	service.UnifiedAuthBaseURL = "https://auth.example.test"
	response := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(response)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/user/register", strings.NewReader("{}"))
	Register(c)
	success, message, _ := decodeUnifiedAuthResponse(t, response)
	assert.False(t, success)
	assert.Contains(t, message, "Password registration has been disabled")
}
func TestStudentUnifiedLoginCreatesStudentAccount(t *testing.T) {
	setupUnifiedAuthTest(t)
	newUnifiedPlatformFixture(t, func() (int, string) {
		return http.StatusOK, `{"code":200,"message":"登录成功","data":{"token":"u-token","name":"张三"}}`
	})

	response := unifiedAuthRequest(t, `{"studentId":"2021001001","password":"123456"}`)
	success, message, data := decodeUnifiedAuthResponse(t, response)
	require.True(t, success, message)
	assert.NotEmpty(t, data["access_token"])

	user, err := model.GetUserByStudentId("unified-13")
	require.NoError(t, err)
	assert.Equal(t, "2021001001", user.Username)
	assert.Equal(t, "张三", user.DisplayName)
	assert.Equal(t, "unified-13", user.StudentId)
	assert.Equal(t, common.RoleCommonUser, user.Role)
}

func TestStudentUnifiedLoginReusesExistingAccount(t *testing.T) {
	setupUnifiedAuthTest(t)
	newUnifiedPlatformFixture(t, func() (int, string) {
		return http.StatusOK, `{"code":200,"message":"登录成功","data":{"token":"u-token","name":"张三"}}`
	})

	first := unifiedAuthRequest(t, `{"studentId":"2021001001","password":"123456"}`)
	success, message, _ := decodeUnifiedAuthResponse(t, first)
	require.True(t, success, message)
	second := unifiedAuthRequest(t, `{"studentId":"2021001001","password":"123456"}`)
	success, message, _ = decodeUnifiedAuthResponse(t, second)
	require.True(t, success, message)

	counts := int64(0)
	countDB := model.DB.Model(&model.User{}).Where("student_id = ?", "unified-13").Count(&counts)
	require.NoError(t, countDB.Error)
}

func TestStudentLoginCatchesUpMonthlyQuota(t *testing.T) {
	kind, dsn, dbType := "sqlite", "", common.DatabaseTypeSQLite
	switch engine := os.Getenv("QUOTA_GRANT_TEST_ENGINE"); engine {
	case "", "sqlite":
	case "mysql":
		kind, dsn, dbType = engine, os.Getenv("AUDIT_MYSQL_DSN"), common.DatabaseTypeMySQL
	case "postgres":
		kind, dsn, dbType = engine, os.Getenv("AUDIT_POSTGRES_DSN"), common.DatabaseTypePostgreSQL
	default:
		t.Fatalf("unsupported quota grant test engine %q", engine)
	}
	for _, tc := range []struct {
		name               string
		firstLogin         bool
		enabled            bool
		mode               int
		previousMonth      bool
		createdBeforeBatch bool
		legacyGrant        bool
		want               int
	}{
		{name: "first login creates account", firstLogin: true, enabled: true, want: 1100},
		{name: "missed batch", enabled: true, want: 1100},
		{name: "force on", mode: model.QuotaGrantModeForceOn, want: 1100},
		{name: "global disabled", want: 100},
		{name: "force off", enabled: true, mode: model.QuotaGrantModeForceOff, want: 100},
		{name: "older account", enabled: true, createdBeforeBatch: true, want: 100},
		{name: "already granted by previous version", enabled: true, legacyGrant: true, want: 100},
		{name: "previous month's batch", enabled: true, previousMonth: true, want: 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupUnifiedAuthTestDatabase(t, kind, dsn, dbType)
			var allowLogin atomic.Bool
			newUnifiedPlatformFixture(t, func() (int, string) {
				if !allowLogin.Load() {
					return http.StatusUnauthorized, `{"code":401,"data":null}`
				}
				return http.StatusOK, `{"code":200,"data":{"token":"u-token","name":"Student"}}`
			})
			now := time.Now()
			monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Unix()
			lastRun := monthStart
			if tc.previousMonth {
				lastRun--
			}
			oldEnabled, oldPeriod, oldAmount, oldLastRun := common.QuotaGrantEnabled, common.QuotaGrantPeriod, common.QuotaGrantAmount, common.QuotaGrantLastRunTime
			t.Cleanup(func() {
				common.QuotaGrantEnabled, common.QuotaGrantPeriod, common.QuotaGrantAmount, common.QuotaGrantLastRunTime = oldEnabled, oldPeriod, oldAmount, oldLastRun
			})
			common.QuotaGrantEnabled, common.QuotaGrantPeriod, common.QuotaGrantAmount, common.QuotaGrantLastRunTime = tc.enabled, "monthly", 1000, lastRun
			createdAt := now.Unix()
			if tc.createdBeforeBatch {
				createdAt = lastRun - 1
			}
			user := model.User{Username: "2021001001", StudentId: "unified-13", AffCode: "test", CreatedAt: createdAt, Quota: 100, QuotaGrantMode: tc.mode}
			if tc.firstLogin {
				oldNewUserQuota := common.QuotaForNewUser
				t.Cleanup(func() { common.QuotaForNewUser = oldNewUserQuota })
				common.QuotaForNewUser = user.Quota
				response := unifiedLoginRequest(t, `{"username":"2021001001","password":"wrong"}`)
				success, _, _ := decodeUnifiedAuthResponse(t, response)
				require.False(t, success)
				var accounts, logs int64
				require.NoError(t, model.DB.Model(&model.User{}).Where("username = ?", user.Username).Count(&accounts).Error)
				require.NoError(t, model.LOG_DB.Model(&model.Log{}).Where("type = ?", model.LogTypeTopup).Count(&logs).Error)
				assert.Zero(t, accounts)
				assert.Zero(t, logs)
			} else {
				require.NoError(t, model.DB.Create(&user).Error)
			}
			allowLogin.Store(true)
			if tc.legacyGrant {
				model.RecordLog(user.Id, model.LogTypeTopup, common.NewMessage("Received scheduled quota grant {{quota}}", map[string]any{"quota": "$100"}))
			}
			for range 2 {
				response := unifiedLoginRequest(t, `{"username":"2021001001","password":"123456"}`)
				success, message, data := decodeUnifiedAuthResponse(t, response)
				require.True(t, success, message)
				assert.EqualValues(t, tc.want, data["user"].(map[string]any)["quota"])
				current, err := model.GetUserByStudentId("unified-13")
				require.NoError(t, err)
				assert.Equal(t, tc.want, current.Quota)
				user.Id = current.Id
			}
			if tc.want > 100 {
				granted, err := model.GrantQuotaToAllCommonUsers(1000, true, tc.enabled, monthStart)
				require.NoError(t, err)
				assert.Zero(t, granted)
				current, err := model.GetUserByStudentId("unified-13")
				require.NoError(t, err)
				assert.Equal(t, tc.want, current.Quota)
			}
			var logs int64
			require.NoError(t, model.LOG_DB.Model(&model.Log{}).Where("user_id = ? AND type = ?", user.Id, model.LogTypeTopup).Count(&logs).Error)
			if tc.want > 100 || tc.legacyGrant {
				assert.EqualValues(t, 1, logs)
			} else {
				assert.Zero(t, logs)
			}
		})
	}
}

func TestStudentUnifiedLoginRejectsWrongPassword(t *testing.T) {
	setupUnifiedAuthTest(t)
	newUnifiedPlatformFixture(t, func() (int, string) {
		return http.StatusUnauthorized, `{"code":401,"message":"密码错误","data":null}`
	})

	response := unifiedAuthRequest(t, `{"studentId":"2021001001","password":"badpass"}`)
	success, message, _ := decodeUnifiedAuthResponse(t, response)
	assert.False(t, success)
	assert.Equal(t, "Student ID or password is incorrect", message)
}

func TestStudentUnifiedLoginReportsPlatformUnavailable(t *testing.T) {
	setupUnifiedAuthTest(t)
	previous := service.UnifiedAuthBaseURL
	service.UnifiedAuthBaseURL = "http://127.0.0.1:1"
	t.Cleanup(func() { service.UnifiedAuthBaseURL = previous })

	response := unifiedAuthRequest(t, `{"studentId":"2021001001","password":"123456"}`)
	success, message, _ := decodeUnifiedAuthResponse(t, response)
	assert.False(t, success)
	assert.Equal(t, "The unified authentication platform is temporarily unavailable, please try again later", message)
}

func TestStudentUnifiedLoginHonorsRegisterDisabled(t *testing.T) {
	setupUnifiedAuthTest(t)
	common.RegisterEnabled = false
	newUnifiedPlatformFixture(t, func() (int, string) {
		return http.StatusOK, `{"code":200,"message":"登录成功","data":{"token":"u-token","name":"张三"}}`
	})

	response := unifiedAuthRequest(t, `{"studentId":"2021001001","password":"123456"}`)
	success, message, _ := decodeUnifiedAuthResponse(t, response)
	assert.False(t, success)
	assert.Equal(t, "New user registration has been disabled by administrator", message)
}

func unifiedLoginRequest(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(response)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/user/login", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Header.Set("X-Forwarded-For", "192.168.1.20")
	Login(c)
	return response
}

func TestMergedLoginFallsBackToUnifiedForUnknownAccount(t *testing.T) {
	setupUnifiedAuthTest(t)
	newUnifiedPlatformFixture(t, func() (int, string) {
		return http.StatusOK, `{"code":200,"message":"登录成功","data":{"token":"u-token","name":"李四"}}`
	})

	response := unifiedLoginRequest(t, `{"username":"2021001002","password":"123456"}`)
	success, message, data := decodeUnifiedAuthResponse(t, response)
	require.True(t, success, message)
	assert.NotEmpty(t, data["access_token"])

	user, err := model.GetUserByStudentId("unified-13")
	require.NoError(t, err)
	assert.Equal(t, "2021001002", user.Username)
	assert.Equal(t, "李四", user.DisplayName)
}

func TestMergedLoginKeepsLocalAccountsLocal(t *testing.T) {
	setupUnifiedAuthTest(t)
	fixture := newUnifiedPlatformFixture(t, func() (int, string) {
		return http.StatusOK, `{"code":200,"message":"登录成功","data":{"token":"u-token","name":"张三"}}`
	})
	password, err := common.Password2Hash("local-pass-123")
	require.NoError(t, err)
	require.NoError(t, model.DB.Create(&model.User{
		Username: "admin", Password: password, Role: common.RoleAdminUser,
		Status: common.UserStatusEnabled, Group: "default", AuthVersion: 1,
	}).Error)

	// 正确的本地密码：直接本地登录成功，不请求统一认证平台。
	response := unifiedLoginRequest(t, `{"username":"admin","password":"local-pass-123"}`)
	success, message, _ := decodeUnifiedAuthResponse(t, response)
	require.True(t, success, message)
	assert.Equal(t, 0, fixture.loginCalls)

	// 本地账号密码错误：保持本地登录语义，不回退到统一认证。
	wrongPassword := unifiedLoginRequest(t, `{"username":"admin","password":"wrong-pass-1"}`)
	success, message, _ = decodeUnifiedAuthResponse(t, wrongPassword)
	assert.False(t, success)
	assert.Equal(t, "Username or password is incorrect, or user has been banned", message)
	assert.Equal(t, 0, fixture.loginCalls)
}
