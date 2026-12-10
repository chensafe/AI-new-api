package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

const (
	loginIPAbuseAccountWindow = 10 * time.Minute
	loginIPAbuseRateWindow    = 5 * time.Minute
	loginIPAbuseBlockDuration = 12 * time.Hour
	loginIPAbuseAccountLimit  = 10
	loginIPAbuse429Limit      = 10
	loginIPAbuseMemoryLimit   = 10000
)

const loginIPAbuseScript = `
if redis.call('EXISTS', KEYS[1]) == 1 then
  return {0, 1, 0}
end
local count
if ARGV[1] == 'account' then
  local added = redis.call('SADD', KEYS[2], ARGV[2])
  if added == 1 then redis.call('EXPIRE', KEYS[2], ARGV[4]) end
  count = redis.call('SCARD', KEYS[2])
else
  count = redis.call('INCR', KEYS[3])
  if count == 1 then redis.call('EXPIRE', KEYS[3], ARGV[5]) end
end
if count >= tonumber(ARGV[3]) then
  local banned = redis.call('SET', KEYS[1], ARGV[1], 'EX', ARGV[6], 'NX')
  if banned then return {count, 1, 1} end
end
return {count, 0, 0}
`

type loginIPAbuseEntry struct {
	accounts   map[string]struct{}
	accountsAt time.Time
	rateCount  int
	rateAt     time.Time
	bannedTill time.Time
}

var loginIPAbuseMemory = struct {
	sync.Mutex
	entries map[string]*loginIPAbuseEntry
}{entries: make(map[string]*loginIPAbuseEntry)}

func loginIPAbuseKey(kind, value string) string {
	return "security:login-ip-abuse:v1:" + kind + ":" + common.GenerateHMACWithKey([]byte(common.SessionSecret), value)
}

func loginIPAbuseTrack(c *gin.Context, kind, account string) {
	if c == nil || c.Request == nil {
		return
	}
	ip := c.ClientIP()
	if ip == "" {
		return
	}

	identity := loginIPAbuseKey("ip", ip)
	accountHash := common.GenerateHMACWithKey([]byte(common.SessionSecret), strings.ToLower(strings.TrimSpace(account)))
	count, newlyBanned, err := trackLoginIPAbuse(c.Request.Context(), identity, kind, accountHash)
	if err != nil {
		logger.LogError(c.Request.Context(), common.LogText("login abuse tracking failed: %v", err))
		return
	}
	if newlyBanned {
		recordLoginIPAbuseAudit(c, kind, count)
	}
}

func TrackLoginIPAbuseAccount(c *gin.Context, account string) {
	if c == nil || strings.TrimSpace(account) == "" || c.GetBool("login_abuse_account_tracked") {
		return
	}
	c.Set("login_abuse_account_tracked", true)
	loginIPAbuseTrack(c, "account", account)
}

func LoginIPAbuseGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if ip == "" {
			c.Next()
			return
		}
		blocked, ttl, err := loginIPAbuseIsBlocked(c.Request.Context(), loginIPAbuseKey("ip", ip))
		if err != nil {
			logger.LogError(c.Request.Context(), common.LogText("login abuse block check failed: %v", err))
			c.Status(http.StatusServiceUnavailable)
			c.Abort()
			return
		}
		if blocked {
			writeRateLimited(c, ttl)
			return
		}

		c.Next()
		if c.Writer.Status() == http.StatusTooManyRequests {
			loginIPAbuseTrack(c, "429", "")
		}
	}
}

func trackLoginIPAbuse(ctx context.Context, identity, kind, accountHash string) (int64, bool, error) {
	if common.RedisEnabled && common.RDB != nil {
		return trackLoginIPAbuseRedis(ctx, identity, kind, accountHash)
	}
	count, newlyBanned := trackLoginIPAbuseMemory(identity, kind, accountHash, time.Now())
	return count, newlyBanned, nil
}

func trackLoginIPAbuseRedis(ctx context.Context, identity, kind, accountHash string) (int64, bool, error) {
	accountKey := "security:login-ip-abuse:v1:accounts:" + identity
	rateKey := "security:login-ip-abuse:v1:429:" + identity
	limit := loginIPAbuseAccountLimit
	if kind != "account" {
		limit, accountHash = loginIPAbuse429Limit, ""
	}

	result, err := common.RDB.Eval(ctx, loginIPAbuseScript, []string{identity, accountKey, rateKey}, kind, accountHash, limit, int64(loginIPAbuseAccountWindow.Seconds()), int64(loginIPAbuseRateWindow.Seconds()), int64(loginIPAbuseBlockDuration.Seconds())).Int64Slice()
	if err != nil {
		return 0, false, err
	}
	if len(result) != 3 {
		return 0, false, fmt.Errorf("unexpected login abuse Redis reply length %d", len(result))
	}
	return result[0], result[1] == 1, nil
}

func trackLoginIPAbuseMemory(identity, kind, accountHash string, now time.Time) (int64, bool) {
	loginIPAbuseMemory.Lock()
	defer loginIPAbuseMemory.Unlock()

	for key, entry := range loginIPAbuseMemory.entries {
		if now.After(entry.bannedTill) && (entry.accountsAt.IsZero() || now.Sub(entry.accountsAt) >= loginIPAbuseAccountWindow) && (entry.rateAt.IsZero() || now.Sub(entry.rateAt) >= loginIPAbuseRateWindow) {
			delete(loginIPAbuseMemory.entries, key)
		}
	}
	entry := loginIPAbuseMemory.entries[identity]
	if entry == nil {
		if len(loginIPAbuseMemory.entries) >= loginIPAbuseMemoryLimit {
			return 0, false
		}
		entry = &loginIPAbuseEntry{}
		loginIPAbuseMemory.entries[identity] = entry
	}
	if entry.bannedTill.After(now) {
		if kind == "account" {
			return int64(len(entry.accounts)), false
		}
		return int64(entry.rateCount), false
	}
	if kind == "account" {
		if entry.accountsAt.IsZero() || now.Sub(entry.accountsAt) >= loginIPAbuseAccountWindow {
			entry.accountsAt = now
			entry.accounts = make(map[string]struct{})
		}
		entry.accounts[accountHash] = struct{}{}
		newlyBanned := len(entry.accounts) >= loginIPAbuseAccountLimit && entry.bannedTill.Before(now)
		if newlyBanned {
			entry.bannedTill = now.Add(loginIPAbuseBlockDuration)
		}
		return int64(len(entry.accounts)), newlyBanned
	}
	if entry.rateAt.IsZero() || now.Sub(entry.rateAt) >= loginIPAbuseRateWindow {
		entry.rateAt = now
		entry.rateCount = 0
	}
	entry.rateCount++
	newlyBanned := entry.rateCount >= loginIPAbuse429Limit && entry.bannedTill.Before(now)
	if newlyBanned {
		entry.bannedTill = now.Add(loginIPAbuseBlockDuration)
	}
	return int64(entry.rateCount), newlyBanned
}

func loginIPAbuseIsBlocked(ctx context.Context, identity string) (bool, int64, error) {
	if common.RedisEnabled && common.RDB != nil {
		seconds, err := common.RDB.TTL(ctx, identity).Result()
		if err != nil {
			return false, 0, err
		}
		if seconds > 0 {
			return true, int64(seconds.Seconds()), nil
		}
		return false, 0, nil
	}

	loginIPAbuseMemory.Lock()
	defer loginIPAbuseMemory.Unlock()
	entry := loginIPAbuseMemory.entries[identity]
	if entry == nil || !entry.bannedTill.After(time.Now()) {
		return false, 0, nil
	}
	return true, int64(time.Until(entry.bannedTill).Seconds()), nil
}

func recordLoginIPAbuseAudit(c *gin.Context, reason string, count int64) {
	window := loginIPAbuseAccountWindow
	if reason != "account" {
		window = loginIPAbuseRateWindow
	}
	metric := "distinct_accounts"
	if reason != "account" {
		metric = "login_429_responses"
	}
	model.RecordAuditLog(c, model.AuditLog{
		ActorRole: 0,
		Username:  "security-system",
		Category:  model.AuditCategorySecurity,
		Action:    "security.login_ip_temporarily_blocked",
		Status:    http.StatusTooManyRequests,
		Success:   false,
		Content:   "Login abuse threshold reached; client IP temporarily blocked",
		Other: model.AuditOther{Op: &model.AuditOperation{
			Action: "security.login_ip_temporarily_blocked",
			Params: model.AuditFields{
				"reason":             reason,
				"metric":             metric,
				"count":              count,
				"window_sec":         int64(window.Seconds()),
				"block_duration_sec": int64(loginIPAbuseBlockDuration.Seconds()),
			},
		}},
	})
}
