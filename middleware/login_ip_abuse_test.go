package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestLoginIPAbuseGuardBlocksAfterDistinctAccounts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previousRedisEnabled, previousRDB := common.RedisEnabled, common.RDB
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	require.NoError(t, client.Ping(context.Background()).Err())
	common.RedisEnabled, common.RDB = true, client
	useLoginIPAbuseAuditDB(t)
	t.Cleanup(func() {
		common.RedisEnabled, common.RDB = previousRedisEnabled, previousRDB
		require.NoError(t, client.Close())
	})

	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.POST("/login", LoginIPAbuseGuard(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	for account := range 9 {
		for range 2 {
			TrackLoginIPAbuseAccount(loginIPAbuseTestContext("192.0.2.80:1234"), fmt.Sprintf("user:%d", account))
		}
	}
	assert.Equal(t, http.StatusNoContent, performLoginIPAbuseRequest(router, "192.0.2.80:1234").Code)
	context := loginIPAbuseTestContext("192.0.2.80:1234")
	TrackLoginIPAbuseAccount(context, "user:9")
	recorder := performLoginIPAbuseRequest(router, "192.0.2.80:1234")
	assert.Equal(t, http.StatusTooManyRequests, recorder.Code)
	assert.Equal(t, "43200", recorder.Header().Get("Retry-After"))
	var audits []model.AuditLog
	require.NoError(t, model.LOG_DB.Find(&audits).Error)
	require.Len(t, audits, 1)
	assert.Equal(t, "security.login_ip_temporarily_blocked", audits[0].Action)
	assert.Equal(t, model.AuditCategorySecurity, audits[0].Category)
	assert.Equal(t, "192.0.2.80", audits[0].Ip)
	assert.JSONEq(t, `"account"`, string(audits[0].Other.Op.Params["reason"].(json.RawMessage)))
	assert.JSONEq(t, `10`, string(audits[0].Other.Op.Params["count"].(json.RawMessage)))
	assert.NotContains(t, audits[0].Content, "user:9")
	assert.Equal(t, http.StatusNoContent, performLoginIPAbuseRequest(router, "192.0.2.82:1234").Code)
}

func TestLoginIPAbuseRateLimitThresholdAndExpiry(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previousRedisEnabled, previousRDB := common.RedisEnabled, common.RDB
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	require.NoError(t, client.Ping(context.Background()).Err())
	common.RedisEnabled, common.RDB = true, client
	useLoginIPAbuseAuditDB(t)
	t.Cleanup(func() {
		common.RedisEnabled, common.RDB = previousRedisEnabled, previousRDB
		require.NoError(t, client.Close())
	})

	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.POST("/login", LoginIPAbuseGuard(), func(c *gin.Context) { c.Status(http.StatusTooManyRequests) })
	for range 9 {
		assert.Equal(t, http.StatusTooManyRequests, performLoginIPAbuseRequest(router, "192.0.2.81:1234").Code)
	}
	assert.Equal(t, http.StatusTooManyRequests, performLoginIPAbuseRequest(router, "192.0.2.81:1234").Code)
	assert.Equal(t, "43200", performLoginIPAbuseRequest(router, "192.0.2.81:1234").Header().Get("Retry-After"))

	server.FastForward(12 * time.Hour)
	response := performLoginIPAbuseRequest(router, "192.0.2.81:1234")
	assert.Equal(t, http.StatusTooManyRequests, response.Code)
	assert.Empty(t, response.Header().Get("Retry-After"))
}

func loginIPAbuseTestContext(remoteAddr string) *gin.Context {
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/login", nil)
	context.Request.RemoteAddr = remoteAddr
	return context
}

func performLoginIPAbuseRequest(router http.Handler, remoteAddr string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/login", nil)
	request.RemoteAddr = remoteAddr
	router.ServeHTTP(recorder, request)
	return recorder
}

func useLoginIPAbuseAuditDB(t *testing.T) {
	t.Helper()
	previousLogDB := model.LOG_DB
	previousLogType := common.LogDatabaseType()
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/audit.db"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.AuditLog{}))
	model.LOG_DB = db
	common.SetLogDatabaseType(common.DatabaseTypeSQLite)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		model.LOG_DB = previousLogDB
		common.SetLogDatabaseType(previousLogType)
		require.NoError(t, sqlDB.Close())
	})
}

func TestLoginIPAbuseInMemoryFallbackBlocksAndExpires(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previousRedisEnabled, previousRDB := common.RedisEnabled, common.RDB
	common.RedisEnabled, common.RDB = false, nil
	loginIPAbuseMemory.Lock()
	loginIPAbuseMemory.entries = make(map[string]*loginIPAbuseEntry)
	loginIPAbuseMemory.Unlock()
	t.Cleanup(func() {
		common.RedisEnabled, common.RDB = previousRedisEnabled, previousRDB
		loginIPAbuseMemory.Lock()
		loginIPAbuseMemory.entries = make(map[string]*loginIPAbuseEntry)
		loginIPAbuseMemory.Unlock()
	})
	useLoginIPAbuseAuditDB(t)

	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.POST("/login", LoginIPAbuseGuard(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	for account := range 10 {
		TrackLoginIPAbuseAccount(loginIPAbuseTestContext("192.0.2.83:1234"), fmt.Sprintf("account:%d", account))
	}
	blocked := performLoginIPAbuseRequest(router, "192.0.2.83:1234")
	assert.Equal(t, http.StatusTooManyRequests, blocked.Code)
	assert.NotEmpty(t, blocked.Header().Get("Retry-After"))
	assert.LessOrEqual(t, blocked.Header().Get("Retry-After"), "43200")
}
