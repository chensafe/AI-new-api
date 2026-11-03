package service

import (
	"fmt"
	"sync"
	"testing"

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

func TestProjectLikeConcurrentRequestsRemainConsistent(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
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

func TestProjectViewCountDeduplicatesAndIgnoresUnpublished(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project := createProjectInteractionTestProject(t, fixture, model.ProjectPublicationStatusPublished)
	projectViewDedupMu.Lock()
	projectViewDedup = make(map[string]int64)
	projectViewDedupMu.Unlock()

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

func TestProjectInteractionDatabaseMatrix(t *testing.T) {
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

			viewed, err := RecordProjectView(project.Id, "database-matrix-viewer-"+testCase.name)
			require.NoError(t, err)
			assert.True(t, viewed.Counted)
			assert.Equal(t, int64(1), viewed.ViewCount)
		})
	}
}
