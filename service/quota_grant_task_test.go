package service

import (
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
)

func withGrantPeriod(t *testing.T, period string) {
	t.Helper()
	original := common.QuotaGrantPeriod
	t.Cleanup(func() { common.QuotaGrantPeriod = original })
	common.QuotaGrantPeriod = period
}

func TestQuotaGrantDueForDailyPeriod(t *testing.T) {
	withGrantPeriod(t, "daily")
	base := time.Date(2026, 3, 1, 9, 0, 0, 0, time.Local)

	assert.True(t, quotaGrantDue(base, 0), "no prior run is always due")
	assert.False(t, quotaGrantDue(base.Add(2*time.Hour), base.Unix()), "same day is not due again")
	assert.True(t, quotaGrantDue(base.Add(24*time.Hour), base.Unix()), "next day is due")
}

func TestQuotaGrantDueForWeeklyPeriod(t *testing.T) {
	withGrantPeriod(t, "weekly")
	monday := time.Date(2026, 3, 2, 9, 0, 0, 0, time.Local)
	sunday := monday.AddDate(0, 0, 6)

	assert.False(t, quotaGrantDue(sunday, monday.Unix()), "same ISO week is not due again")
	assert.True(t, quotaGrantDue(monday.AddDate(0, 0, 7), monday.Unix()), "next week is due")
}

func TestQuotaGrantDueForMonthlyPeriod(t *testing.T) {
	withGrantPeriod(t, "monthly")
	first := time.Date(2026, 3, 1, 9, 0, 0, 0, time.Local)

	assert.False(t, quotaGrantDue(time.Date(2026, 3, 31, 23, 0, 0, 0, time.Local), first.Unix()), "same month is not due again")
	assert.True(t, quotaGrantDue(time.Date(2026, 4, 1, 0, 5, 0, 0, time.Local), first.Unix()), "next month is due")
}

func TestQuotaGrantPeriodBoundaryDefaultsToMonthly(t *testing.T) {
	withGrantPeriod(t, "unexpected")
	when := time.Date(2026, 7, 15, 0, 0, 0, 0, time.Local)
	assert.Equal(t, "2026-07", quotaGrantPeriodBoundary(when))
}
