package model

import (
	"fmt"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func resetQuotaGrantUsers(t *testing.T) {
	t.Helper()
	require.NoError(t, DB.AutoMigrate(&User{}))
	require.NoError(t, DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Unscoped().Delete(&User{}).Error)
	require.NoError(t, DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Unscoped().Delete(&Log{}).Error)
}

type quotaGrantSeed struct {
	role  int
	quota int
	mode  int
}

func seedQuotaGrantUsers(t *testing.T, seeds map[int]quotaGrantSeed) {
	t.Helper()
	users := make([]User, 0, len(seeds))
	for id, seed := range seeds {
		role := seed.role
		if role == 0 {
			role = common.RoleCommonUser
		}
		users = append(users, User{
			Id:             id,
			Username:       fmt.Sprintf("user-%d", id),
			Role:           role,
			Quota:          seed.quota,
			QuotaGrantMode: seed.mode,
			AffCode:        fmt.Sprintf("aff-%d", id),
		})
	}
	require.NoError(t, DB.Create(&users).Error)
}

func loadQuota(t *testing.T, id int) int {
	t.Helper()
	var user User
	require.NoError(t, DB.Select("quota").First(&user, id).Error)
	return user.Quota
}

func TestGrantQuotaToAllCommonUsersAccumulatesAndSkipsAdmins(t *testing.T) {
	resetQuotaGrantUsers(t)
	seedQuotaGrantUsers(t, map[int]quotaGrantSeed{
		1: {quota: 500},
		2: {quota: 0},
		3: {role: common.RoleAdminUser},
		4: {role: common.RoleRootUser},
	})

	granted, err := GrantQuotaToAllCommonUsers(1000, false, true, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, granted)
	assert.Equal(t, 1500, loadQuota(t, 1))
	assert.Equal(t, 1000, loadQuota(t, 2))
	assert.Equal(t, 0, loadQuota(t, 3), "admin must not be granted")
	assert.Equal(t, 0, loadQuota(t, 4), "root must not be granted")
}

func TestGrantQuotaToAllCommonUsersClearsExistingQuota(t *testing.T) {
	resetQuotaGrantUsers(t)
	seedQuotaGrantUsers(t, map[int]quotaGrantSeed{1: {quota: 5000}, 2: {quota: 0}})

	granted, err := GrantQuotaToAllCommonUsers(800, true, true, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, granted)
	assert.Equal(t, 800, loadQuota(t, 1), "clear-zero replaces the remaining balance")
	assert.Equal(t, 800, loadQuota(t, 2))
}

func TestGrantQuotaToAllCommonUsersCapsAtWalletLimit(t *testing.T) {
	resetQuotaGrantUsers(t)
	seedQuotaGrantUsers(t, map[int]quotaGrantSeed{1: {quota: common.MaxWalletQuota - 100}})

	_, err := GrantQuotaToAllCommonUsers(1000, false, true, 0)
	require.NoError(t, err)
	assert.Equal(t, common.MaxWalletQuota, loadQuota(t, 1))
}

func TestGrantQuotaToAllCommonUsersIgnoresNonPositiveAmount(t *testing.T) {
	resetQuotaGrantUsers(t)
	seedQuotaGrantUsers(t, map[int]quotaGrantSeed{1: {}})

	for _, amount := range []int{0, -10} {
		granted, err := GrantQuotaToAllCommonUsers(amount, false, true, 0)
		require.NoError(t, err)
		assert.Equal(t, 0, granted)
	}
	assert.Equal(t, 0, loadQuota(t, 1))
}

func TestGrantQuotaToAllCommonUsersWritesFlowLog(t *testing.T) {
	resetQuotaGrantUsers(t)
	seedQuotaGrantUsers(t, map[int]quotaGrantSeed{1: {}})

	_, err := GrantQuotaToAllCommonUsers(1000, false, true, 0)
	require.NoError(t, err)

	var logs []Log
	require.NoError(t, DB.Where("user_id = ? AND type = ?", 1, LogTypeTopup).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Contains(t, logs[0].Content, "scheduled quota grant")
}

func TestGrantQuotaRespectsPerUserOverridesWhenGlobalDisabled(t *testing.T) {
	resetQuotaGrantUsers(t)
	seedQuotaGrantUsers(t, map[int]quotaGrantSeed{
		1: {quota: 0, mode: QuotaGrantModeFollowGlobal},
		2: {quota: 0, mode: QuotaGrantModeForceOn},
		3: {quota: 0, mode: QuotaGrantModeForceOff},
	})

	granted, err := GrantQuotaToAllCommonUsers(1000, false, false, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, granted)
	assert.Equal(t, 0, loadQuota(t, 1), "follow-global stays off while the global switch is off")
	assert.Equal(t, 1000, loadQuota(t, 2), "force-on grants even when the global switch is off")
	assert.Equal(t, 0, loadQuota(t, 3))
}

func TestGrantQuotaRespectsPerUserOverridesWhenGlobalEnabled(t *testing.T) {
	resetQuotaGrantUsers(t)
	seedQuotaGrantUsers(t, map[int]quotaGrantSeed{
		1: {quota: 0, mode: QuotaGrantModeFollowGlobal},
		2: {quota: 0, mode: QuotaGrantModeForceOn},
		3: {quota: 0, mode: QuotaGrantModeForceOff},
	})

	granted, err := GrantQuotaToAllCommonUsers(1000, false, true, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, granted)
	assert.Equal(t, 1000, loadQuota(t, 1))
	assert.Equal(t, 1000, loadQuota(t, 2))
	assert.Equal(t, 0, loadQuota(t, 3), "force-off blocks the grant while the global switch is on")
}

func TestUpdateUserQuotaGrantModePersistsAndValidates(t *testing.T) {
	resetQuotaGrantUsers(t)
	seedQuotaGrantUsers(t, map[int]quotaGrantSeed{1: {}})

	require.NoError(t, UpdateUserQuotaGrantMode(1, QuotaGrantModeForceOff))
	var user User
	require.NoError(t, DB.Select("quota_grant_mode").First(&user, 1).Error)
	assert.Equal(t, QuotaGrantModeForceOff, user.QuotaGrantMode)

	assert.Error(t, UpdateUserQuotaGrantMode(1, 99))
	assert.Error(t, UpdateUserQuotaGrantMode(0, QuotaGrantModeForceOn))
	assert.ErrorIs(t, UpdateUserQuotaGrantMode(404, QuotaGrantModeForceOn), gorm.ErrRecordNotFound)
}
