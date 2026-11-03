package model

import (
	"errors"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"

	"gorm.io/gorm"
)

const quotaGrantBatchSize = 300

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
func GrantQuotaToAllCommonUsers(amount int, clearZero bool, globalEnabled bool) (int, error) {
	if amount <= 0 {
		return 0, nil
	}
	granted := 0
	lastID := 0
	for {
		var users []User
		if err := DB.Select("id", "quota").
			Where("role = ? AND id > ?", common.RoleCommonUser, lastID).
			Where("quota_grant_mode = ? OR (quota_grant_mode = ? AND ?)", QuotaGrantModeForceOn, QuotaGrantModeFollowGlobal, globalEnabled).
			Order("id asc").
			Limit(quotaGrantBatchSize).
			Find(&users).Error; err != nil {
			return granted, err
		}
		if len(users) == 0 {
			break
		}
		var creditedIDs []int
		err := DB.Transaction(func(tx *gorm.DB) error {
			creditedIDs = creditedIDs[:0]
			for _, user := range users {
				locked := User{}
				if err := lockForUpdate(tx).Select("id", "quota").First(&locked, user.Id).Error; err != nil {
					return err
				}
				newQuota := common.MaxWalletQuota
				if locked.Quota < common.MaxWalletQuota-amount {
					if clearZero {
						newQuota = amount
					} else {
						newQuota = locked.Quota + amount
					}
				}
				if newQuota == locked.Quota {
					continue
				}
				if err := tx.Model(&User{}).Where("id = ?", locked.Id).Update("quota", newQuota).Error; err != nil {
					return err
				}
				if err := cacheIncrUserQuota(locked.Id, int64(newQuota-locked.Quota)); err != nil {
					common.SysError(common.LogText("failed to sync quota grant for user %d: %s", locked.Id, err.Error()))
				}
				creditedIDs = append(creditedIDs, locked.Id)
			}
			return nil
		})
		if err != nil {
			return granted, err
		}
		// Record flow logs only after commit: RecordLog opens its own write
		// transaction and would deadlock/contend with the grant transaction
		// on single-writer SQLite.
		for _, userId := range creditedIDs {
			RecordLog(userId, LogTypeTopup, common.NewMessage("Received scheduled quota grant {{quota}}", map[string]any{"quota": logger.FormatQuota(amount)}))
		}
		granted += len(creditedIDs)
		lastID = users[len(users)-1].Id
	}
	return granted, nil
}
