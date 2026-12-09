package model

import (
	"errors"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"

	"gorm.io/gorm"
)

const quotaGrantBatchSize = 300
const scheduledQuotaGrantMessage = "Received scheduled quota grant {{quota}}"

// Per-user override of the scheduled quota grant. The default follows the
// global switch; the other two pin the user on or off regardless of it.
const (
	QuotaGrantModeFollowGlobal = 0
	QuotaGrantModeForceOn      = 1
	QuotaGrantModeForceOff     = 2
)

// UpdateUserQuotaGrantMode stores the tri-state override for one user.
func UpdateUserQuotaGrantMode(userID, mode int) error {
	if userID <= 0 || mode < QuotaGrantModeFollowGlobal || mode > QuotaGrantModeForceOff {
		return errors.New("invalid quota grant mode")
	}
	result := DB.Model(&User{}).Where("id = ?", userID).Update("quota_grant_mode", mode)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// GrantQuotaToAllCommonUsers credits `amount` to every eligible common user in
// batches. A user is eligible when their override is force-on, or when they
// follow the global switch and it is enabled. Administrators never qualify.
// With clearZero, each user's remaining balance is replaced by the grant
// instead of being topped up. Returns the number of users credited.
func GrantQuotaToAllCommonUsers(amount int, clearZero bool, globalEnabled bool, monthStart int64) (int, error) {
	if amount <= 0 {
		return 0, nil
	}
	granted := 0
	lastID := 0
	for {
		var users []User
		if err := eligibleQuotaGrantUsers(DB, globalEnabled).Select("id").
			Where("id > ?", lastID).
			Order("id asc").
			Limit(quotaGrantBatchSize).
			Find(&users).Error; err != nil {
			return granted, err
		}
		if len(users) == 0 {
			break
		}
		var credited []User
		err := DB.Transaction(func(tx *gorm.DB) error {
			for _, user := range users {
				locked := User{}
				query := eligibleQuotaGrantUsers(lockForUpdate(tx), globalEnabled).Select("id", "quota", "monthly_quota_grant")
				if err := query.First(&locked, user.Id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
					continue
				} else if err != nil {
					return err
				}
				if monthStart > 0 && locked.MonthlyQuotaGrant >= monthStart {
					continue
				}
				newQuota := min(amount, common.MaxWalletQuota)
				if !clearZero {
					newQuota = locked.Quota + min(newQuota, max(0, common.MaxWalletQuota-locked.Quota))
				}
				if monthStart == 0 && newQuota == locked.Quota {
					continue
				}
				updates := map[string]any{"quota": newQuota}
				if monthStart > 0 {
					updates["monthly_quota_grant"] = monthStart
				}
				if err := tx.Model(&User{}).Where("id = ?", locked.Id).Updates(updates).Error; err != nil {
					return err
				}
				credited = append(credited, User{Id: locked.Id, Quota: newQuota - locked.Quota})
			}
			return nil
		})
		if err != nil {
			return granted, err
		}
		// Record flow logs only after commit: RecordLog opens its own write
		// transaction and would deadlock/contend with the grant transaction
		// on single-writer SQLite.
		for _, user := range credited {
			if user.Quota != 0 {
				if err := cacheIncrUserQuota(user.Id, int64(user.Quota)); err != nil {
					common.SysError(common.LogText("failed to sync quota grant for user %d: %s", user.Id, err.Error()))
				}
			}
			RecordLog(user.Id, LogTypeTopup, common.NewMessage(scheduledQuotaGrantMessage, map[string]any{"quota": logger.FormatQuota(amount)}))
		}
		granted += len(credited)
		lastID = users[len(users)-1].Id
	}
	return granted, nil
}

func eligibleQuotaGrantUsers(db *gorm.DB, globalEnabled bool) *gorm.DB {
	return db.Where("role = ?", common.RoleCommonUser).
		Where("quota_grant_mode = ? OR (quota_grant_mode = ? AND ?)", QuotaGrantModeForceOn, QuotaGrantModeFollowGlobal, globalEnabled)
}

func MonthlyQuotaGrantPeriodStart(now time.Time) int64 {
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Unix()
}

// GrantMissedMonthlyQuota catches up students who were created after the
// monthly batch started. It never replaces an existing balance.
func GrantMissedMonthlyQuota(userID int, now time.Time) (quota int, granted bool, err error) {
	common.OptionMapRWMutex.RLock()
	period, amount, enabled, lastRun := common.QuotaGrantPeriod, common.QuotaGrantAmount, common.QuotaGrantEnabled, common.QuotaGrantLastRunTime
	common.OptionMapRWMutex.RUnlock()
	monthStart := MonthlyQuotaGrantPeriodStart(now)
	if period != "monthly" || amount <= 0 || lastRun < monthStart || lastRun > now.Unix() {
		return 0, false, nil
	}
	eligible := eligibleQuotaGrantUsers(DB, enabled).Where("id = ? AND status = ? AND created_at >= ? AND monthly_quota_grant < ?", userID, common.UserStatusEnabled, lastRun, monthStart)
	var candidate User
	if err = eligible.Select("id").First(&candidate).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, false, nil
	} else if err != nil {
		return 0, false, err
	}
	// An older deployment could grant to a user created while its batch was
	// scanning. It wrote a ledger entry but did not yet store a month marker.
	var legacyGrant int64
	if err = LOG_DB.Model(&Log{}).Where("user_id = ? AND type = ? AND created_at >= ? AND content LIKE ?", userID, LogTypeTopup, monthStart, "%Received scheduled quota grant%").Limit(1).Count(&legacyGrant).Error; err != nil || legacyGrant > 0 {
		return 0, false, err
	}
	var credit int
	err = DB.Transaction(func(tx *gorm.DB) error {
		var user User
		query := eligibleQuotaGrantUsers(lockForUpdate(tx), enabled).Where("status = ? AND created_at >= ? AND monthly_quota_grant < ?", common.UserStatusEnabled, lastRun, monthStart)
		if err := query.Select("id", "quota").First(&user, userID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		} else if err != nil {
			return err
		}
		credit = min(amount, max(0, common.MaxWalletQuota-user.Quota))
		quota = user.Quota + credit
		result := tx.Model(&User{}).Where("id = ? AND monthly_quota_grant < ?", userID, monthStart).
			Updates(map[string]any{"quota": quota, "monthly_quota_grant": monthStart})
		granted = result.RowsAffected == 1
		return result.Error
	})
	if err != nil || !granted {
		return 0, false, err
	}
	if credit > 0 {
		syncCreditUserQuotaCache(userID, credit, "scheduled quota grant")
		RecordLog(userID, LogTypeTopup, common.NewMessage(scheduledQuotaGrantMessage, map[string]any{"quota": logger.FormatQuota(credit)}))
	}
	return quota, true, nil
}
