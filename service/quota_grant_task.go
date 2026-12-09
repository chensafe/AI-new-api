package service

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"

	"github.com/bytedance/gopkg/util/gopool"
)

const quotaGrantTickInterval = time.Minute

var (
	quotaGrantOnce    sync.Once
	quotaGrantRunning atomic.Bool
)

func StartQuotaGrantTask() {
	quotaGrantOnce.Do(func() {
		if !common.IsMasterNode {
			return
		}
		gopool.Go(func() {
			ctx := context.Background()
			logger.LogInfo(ctx, common.LogText("quota grant task started: tick=%s", quotaGrantTickInterval))
			ticker := time.NewTicker(quotaGrantTickInterval)
			defer ticker.Stop()

			runQuotaGrantOnce()
			for range ticker.C {
				runQuotaGrantOnce()
			}
		})
	})
}

func runQuotaGrantOnce() {
	if !quotaGrantRunning.CompareAndSwap(false, true) {
		return
	}
	defer quotaGrantRunning.Store(false)

	// Force-on users still receive quota while the global switch is off, so the
	// task runs whenever an amount is configured and lets the per-user filter
	// decide eligibility.
	if common.QuotaGrantAmount <= 0 {
		return
	}
	now := time.Now()
	if !quotaGrantDue(now, common.QuotaGrantLastRunTime) {
		return
	}

	granted, err := model.GrantQuotaToAllCommonUsers(common.QuotaGrantAmount, common.QuotaGrantClearZero, common.QuotaGrantEnabled)
	if err != nil {
		logger.LogWarn(context.Background(), common.LogText("quota grant task failed: %v", err))
		return
	}
	if granted == 0 {
		// Nobody qualified, so the period is not consumed: enabling the global
		// switch later in the same period still grants immediately.
		return
	}

	common.QuotaGrantLastRunTime = now.Unix()
	if err := model.UpdateOption("QuotaGrantLastRunTime", strconv.FormatInt(now.Unix(), 10)); err != nil {
		logger.LogWarn(context.Background(), common.LogText("failed to persist quota grant last run time: %v", err))
	}
	if granted > 0 {
		logger.LogInfo(context.Background(), common.LogText("quota grant completed: period=%s amount=%d granted=%d", common.QuotaGrantPeriod, common.QuotaGrantAmount, granted))
	}
}

// quotaGrantDue reports whether the current period still needs a grant.
func quotaGrantDue(now time.Time, lastRun int64) bool {
	if lastRun == 0 {
		return true
	}
	return quotaGrantPeriodBoundary(now) != quotaGrantPeriodBoundary(time.Unix(lastRun, 0))
}

// quotaGrantPeriodBoundary renders the period bucket a timestamp falls into so
// a grant is issued at most once per day/week/month.
func quotaGrantPeriodBoundary(t time.Time) string {
	switch common.QuotaGrantPeriod {
	case "daily":
		return t.Format("2006-01-02")
	case "weekly":
		year, week := t.ISOWeek()
		return fmt.Sprintf("%d-W%02d", year, week)
	default:
		return t.Format("2006-01")
	}
}
