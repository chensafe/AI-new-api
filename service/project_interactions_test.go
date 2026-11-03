package service

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func createProjectInteractionTestProject(t *testing.T, fixture projectMutationServiceFixture, status model.ProjectPublicationStatus) *model.Project {
	t.Helper()
	project := model.Project{
		OwnerId:           fixture.owner.Id,
		CategoryId:        fixture.category.Id,
		Title:             "Interaction Project",
		Summary:           "Interaction summary",
		Description:       "Interaction description",
		PublicationStatus: status,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, model.DB.Create(&project).Error)
	return &project
}

func TestProjectLikeIsIdempotentAndUnlikeHardDeletes(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project := createProjectInteractionTestProject(t, fixture, model.ProjectPublicationStatusPublished)

	first, err := LikeProject(project.Id, fixture.other.Id)
	require.NoError(t, err)
	assert.True(t, first.Liked)
	assert.Equal(t, int64(1), first.LikeCount)

	duplicate, err := LikeProject(project.Id, fixture.other.Id)
	require.NoError(t, err)
	assert.True(t, duplicate.Liked)
	assert.Equal(t, int64(1), duplicate.LikeCount)

	var likeCount int64
	require.NoError(t, db.Unscoped().Model(&model.ProjectLike{}).
		Where("project_id = ? AND user_id = ?", project.Id, fixture.other.Id).
		Count(&likeCount).Error)
	assert.Equal(t, int64(1), likeCount)

	unliked, err := UnlikeProject(project.Id, fixture.other.Id)
	require.NoError(t, err)
	assert.False(t, unliked.Liked)
	assert.Zero(t, unliked.LikeCount)
	require.NoError(t, db.Unscoped().Model(&model.ProjectLike{}).
		Where("project_id = ? AND user_id = ?", project.Id, fixture.other.Id).
		Count(&likeCount).Error)
	assert.Zero(t, likeCount, "unlike must physically delete the unique like row")

	reliked, err := LikeProject(project.Id, fixture.other.Id)
	require.NoError(t, err)
	assert.True(t, reliked.Liked)
	assert.Equal(t, int64(1), reliked.LikeCount)

	draft := createProjectInteractionTestProject(t, fixture, model.ProjectPublicationStatusDraft)
	_, err = LikeProject(draft.Id, fixture.other.Id)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestProjectLikeRestoresSoftDeletedRow(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project := createProjectInteractionTestProject(t, fixture, model.ProjectPublicationStatusPublished)
	like := model.ProjectLike{ProjectId: project.Id, UserId: fixture.other.Id}
	require.NoError(t, db.Create(&like).Error)
	require.NoError(t, db.Delete(&like).Error)

	var deleted model.ProjectLike
	require.NoError(t, db.Unscoped().First(&deleted, like.Id).Error)
	require.True(t, deleted.DeletedAt.Valid)

	restored, err := LikeProject(project.Id, fixture.other.Id)
	require.NoError(t, err)
	assert.True(t, restored.Liked)
	assert.Equal(t, int64(1), restored.LikeCount)

	var stored model.ProjectLike
	require.NoError(t, db.Unscoped().
		Where("project_id = ? AND user_id = ?", project.Id, fixture.other.Id).
		First(&stored).Error)
	assert.False(t, stored.DeletedAt.Valid)
	assert.Equal(t, like.Id, stored.Id)

	duplicate, err := LikeProject(project.Id, fixture.other.Id)
	require.NoError(t, err)
	assert.Equal(t, int64(1), duplicate.LikeCount)
}

func TestProjectLikeConcurrentRequestsRemainConsistent(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project := createProjectInteractionTestProject(t, fixture, model.ProjectPublicationStatusPublished)

	const requestCount = 12
	var waitGroup sync.WaitGroup
	errorsByRequest := make(chan error, requestCount)
	for range requestCount {
		waitGroup.Go(func() {
			_, err := LikeProject(project.Id, fixture.other.Id)
			errorsByRequest <- err
		})
	}
	waitGroup.Wait()
	close(errorsByRequest)
	for requestErr := range errorsByRequest {
		require.NoError(t, requestErr)
	}

	var storedProject model.Project
	require.NoError(t, db.First(&storedProject, project.Id).Error)
	assert.Equal(t, int64(1), storedProject.LikeCount)

	var likeCount int64
	require.NoError(t, db.Unscoped().Model(&model.ProjectLike{}).
		Where("project_id = ? AND user_id = ?", project.Id, fixture.other.Id).
		Count(&likeCount).Error)
	assert.Equal(t, int64(1), likeCount)
}

func TestProjectLikeUnlikeConcurrencyKeepsCountConsistent(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project := createProjectInteractionTestProject(t, fixture, model.ProjectPublicationStatusPublished)

	const requestCount = 24
	var waitGroup sync.WaitGroup
	errorsByRequest := make(chan error, requestCount)
	for i := range requestCount {
		waitGroup.Go(func() {
			var err error
			if i%2 == 0 {
				_, err = LikeProject(project.Id, fixture.other.Id)
			} else {
				_, err = UnlikeProject(project.Id, fixture.other.Id)
			}
			errorsByRequest <- err
		})
	}
	waitGroup.Wait()
	close(errorsByRequest)
	for requestErr := range errorsByRequest {
		require.NoError(t, requestErr)
	}

	var storedProject model.Project
	require.NoError(t, db.First(&storedProject, project.Id).Error)
	var activeLikes int64
	require.NoError(t, db.Model(&model.ProjectLike{}).
		Where("project_id = ? AND user_id = ?", project.Id, fixture.other.Id).
		Count(&activeLikes).Error)
	assert.Equal(t, activeLikes, storedProject.LikeCount)
}

func TestProjectViewCountDeduplicatesAndIgnoresUnpublished(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project := createProjectInteractionTestProject(t, fixture, model.ProjectPublicationStatusPublished)
	previousDeduper := projectViewDeduper
	projectViewDeduper = newProjectViewDeduper(5*time.Minute, time.Minute, 1024, time.Now)
	t.Cleanup(func() {
		projectViewDeduper = previousDeduper
	})

	first, err := RecordProjectView(project.Id, "user:7")
	require.NoError(t, err)
	assert.True(t, first.Counted)
	assert.Equal(t, int64(1), first.ViewCount)

	duplicate, err := RecordProjectView(project.Id, "user:7")
	require.NoError(t, err)
	assert.False(t, duplicate.Counted)
	assert.Equal(t, int64(1), duplicate.ViewCount)

	otherViewer, err := RecordProjectView(project.Id, "ip:198.51.100.20")
	require.NoError(t, err)
	assert.True(t, otherViewer.Counted)
	assert.Equal(t, int64(2), otherViewer.ViewCount)

	draft := createProjectInteractionTestProject(t, fixture, model.ProjectPublicationStatusDraft)
	_, err = RecordProjectView(draft.Id, "user:8")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)

	publishedAfterDraft, err := RecordProjectView(project.Id, "user:8")
	require.NoError(t, err)
	assert.True(t, publishedAfterDraft.Counted, "a rejected unpublished request must release its deduplication claim")
	assert.Equal(t, int64(3), publishedAfterDraft.ViewCount)
}

func TestProjectViewDeduperExpiresEntries(t *testing.T) {
	now := time.Unix(1000, 0)
	deduper := newProjectViewDeduper(5*time.Second, time.Second, 8, func() time.Time { return now })

	_, claimed := deduper.claim("project:user")
	assert.True(t, claimed)
	_, claimed = deduper.claim("project:user")
	assert.False(t, claimed)
	now = now.Add(5 * time.Second)
	_, claimed = deduper.claim("project:user")
	assert.True(t, claimed)
}

func TestProjectViewDeduperCleansExpiredEntriesLazily(t *testing.T) {
	now := time.Unix(2000, 0)
	deduper := newProjectViewDeduper(10*time.Second, 30*time.Second, 8, func() time.Time { return now })

	_, claimed := deduper.claim("stale")
	assert.True(t, claimed)
	now = now.Add(11 * time.Second)
	_, claimed = deduper.claim("active")
	assert.True(t, claimed)
	assert.Equal(t, 2, deduper.size(), "cleanup must not scan the map before the cleanup interval")

	now = now.Add(20 * time.Second)
	_, claimed = deduper.claim("trigger")
	assert.True(t, claimed)
	assert.Equal(t, 1, deduper.size())
}

func TestProjectViewDeduperBoundsEntries(t *testing.T) {
	now := time.Unix(3000, 0)
	deduper := newProjectViewDeduper(time.Hour, time.Hour, 3, func() time.Time { return now })

	_, claimed := deduper.claim("a")
	assert.True(t, claimed)
	_, claimed = deduper.claim("b")
	assert.True(t, claimed)
	_, claimed = deduper.claim("c")
	assert.True(t, claimed)
	_, claimed = deduper.claim("d")
	assert.True(t, claimed)
	assert.Equal(t, 3, deduper.size())
	_, claimed = deduper.claim("d")
	assert.False(t, claimed)
	_, claimed = deduper.claim("a")
	assert.True(t, claimed, "FIFO overflow must evict the oldest claim")
}

func TestProjectViewDeduperConcurrentAccessIsBounded(t *testing.T) {
	deduper := newProjectViewDeduper(time.Hour, time.Hour, 64, time.Now)
	bounded := newProjectViewDeduper(time.Hour, time.Hour, 64, time.Now)
	var accepted atomic.Int64
	var waitGroup sync.WaitGroup
	for i := range 200 {
		waitGroup.Go(func() {
			if _, claimed := deduper.claim("same-key"); claimed {
				accepted.Add(1)
			}
			_, _ = bounded.claim(fmt.Sprintf("unique-key-%d", i))
		})
	}
	waitGroup.Wait()

	assert.Equal(t, int64(1), accepted.Load())
	assert.LessOrEqual(t, bounded.size(), 64)
}

func TestProjectViewDeduperReleaseRequiresCurrentClaimToken(t *testing.T) {
	now := time.Unix(3500, 0)
	deduper := newProjectViewDeduper(5*time.Second, time.Second, 8, func() time.Time { return now })

	firstToken, claimed := deduper.claim("project:user")
	require.True(t, claimed)
	now = now.Add(5 * time.Second)
	secondToken, claimed := deduper.claim("project:user")
	require.True(t, claimed)
	require.NotEqual(t, firstToken, secondToken)

	deduper.release("project:user", firstToken)
	_, claimed = deduper.claim("project:user")
	assert.False(t, claimed, "an old request must not release the newer claim")

	deduper.release("project:user", secondToken)
	_, claimed = deduper.claim("project:user")
	assert.True(t, claimed)
}

func TestProjectViewDedupWindowExpiresForRecordProjectView(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project := createProjectInteractionTestProject(t, fixture, model.ProjectPublicationStatusPublished)
	now := time.Unix(4000, 0)
	previousDeduper := projectViewDeduper
	projectViewDeduper = newProjectViewDeduper(5*time.Second, time.Second, 8, func() time.Time { return now })
	t.Cleanup(func() {
		projectViewDeduper = previousDeduper
	})

	first, err := RecordProjectView(project.Id, "user:expiry")
	require.NoError(t, err)
	assert.True(t, first.Counted)
	duplicate, err := RecordProjectView(project.Id, "user:expiry")
	require.NoError(t, err)
	assert.False(t, duplicate.Counted)

	now = now.Add(5 * time.Second)
	afterExpiry, err := RecordProjectView(project.Id, "user:expiry")
	require.NoError(t, err)
	assert.True(t, afterExpiry.Counted)
	assert.Equal(t, int64(2), afterExpiry.ViewCount)
}

func TestProjectInteractionDatabaseMatrix(t *testing.T) {
	previousDeduper := projectViewDeduper
	projectViewDeduper = newProjectViewDeduper(
		projectViewDedupWindow,
		projectViewDedupCleanupPeriod,
		projectViewDedupMaxEntries,
		time.Now,
	)
	t.Cleanup(func() {
		projectViewDeduper = previousDeduper
	})
	matrix := []struct {
		name    string
		dialect string
		dsnEnv  string
	}{
		{name: "sqlite", dialect: "sqlite"},
		{name: "mysql", dialect: "mysql", dsnEnv: "TEST_MYSQL_DSN"},
		{name: "postgres", dialect: "postgres", dsnEnv: "TEST_POSTGRES_DSN"},
	}
	for _, testCase := range matrix {
		t.Run(testCase.name, func(t *testing.T) {
			dsn := ""
			if testCase.dsnEnv != "" {
				dsn = common.GetEnvOrDefaultString(testCase.dsnEnv, "")
				if dsn == "" {
					t.Skip(fmt.Sprintf("%s is not set", testCase.dsnEnv))
				}
			}
			db := useProjectMutationServiceTestDBDialect(t, testCase.dialect, dsn)
			fixture := seedProjectMutationServiceFixture(t, db)
			project := createProjectInteractionTestProject(t, fixture, model.ProjectPublicationStatusPublished)

			liked, err := LikeProject(project.Id, fixture.other.Id)
			require.NoError(t, err)
			assert.True(t, liked.Liked)
			assert.Equal(t, int64(1), liked.LikeCount)

			unliked, err := UnlikeProject(project.Id, fixture.other.Id)
			require.NoError(t, err)
			assert.False(t, unliked.Liked)
			assert.Zero(t, unliked.LikeCount)

			legacyLike := model.ProjectLike{ProjectId: project.Id, UserId: fixture.admin.Id}
			require.NoError(t, db.Create(&legacyLike).Error)
			require.NoError(t, db.Delete(&legacyLike).Error)
			restored, err := LikeProject(project.Id, fixture.admin.Id)
			require.NoError(t, err)
			assert.Equal(t, int64(1), restored.LikeCount)
			unliked, err = UnlikeProject(project.Id, fixture.admin.Id)
			require.NoError(t, err)
			assert.Zero(t, unliked.LikeCount)

			const concurrentRequests = 8
			var waitGroup sync.WaitGroup
			errorsByRequest := make(chan error, concurrentRequests)
			for range concurrentRequests {
				waitGroup.Go(func() {
					_, err := LikeProject(project.Id, fixture.other.Id)
					errorsByRequest <- err
				})
			}
			waitGroup.Wait()
			close(errorsByRequest)
			for requestErr := range errorsByRequest {
				require.NoError(t, requestErr)
			}
			var storedProject model.Project
			require.NoError(t, db.First(&storedProject, project.Id).Error)
			assert.Equal(t, int64(1), storedProject.LikeCount)

			const mixedRequests = 16
			errorsByRequest = make(chan error, mixedRequests)
			for i := range mixedRequests {
				waitGroup.Go(func() {
					var err error
					if i%2 == 0 {
						_, err = LikeProject(project.Id, fixture.other.Id)
					} else {
						_, err = UnlikeProject(project.Id, fixture.other.Id)
					}
					errorsByRequest <- err
				})
			}
			waitGroup.Wait()
			close(errorsByRequest)
			for requestErr := range errorsByRequest {
				require.NoError(t, requestErr)
			}
			require.NoError(t, db.First(&storedProject, project.Id).Error)
			var activeLikes int64
			require.NoError(t, db.Model(&model.ProjectLike{}).
				Where("project_id = ? AND user_id = ?", project.Id, fixture.other.Id).
				Count(&activeLikes).Error)
			assert.Equal(t, activeLikes, storedProject.LikeCount)

			viewerKey := fmt.Sprintf("database-matrix-viewer-%s-%d", testCase.name, time.Now().UnixNano())
			viewed, err := RecordProjectView(project.Id, viewerKey)
			require.NoError(t, err)
			assert.True(t, viewed.Counted)
			assert.Equal(t, int64(1), viewed.ViewCount)
		})
	}
}
