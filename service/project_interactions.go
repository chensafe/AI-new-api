package service

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/model"

	"gorm.io/gorm"
)

const (
	projectViewDedupWindow        = 5 * time.Minute
	projectViewDedupCleanupPeriod = time.Minute
	projectViewDedupMaxEntries    = 10_000
)

type projectViewDedupeCache struct {
	mu              sync.Mutex
	entries         map[string]time.Time
	ttl             time.Duration
	cleanupInterval time.Duration
	maxEntries      int
	now             func() time.Time
	lastCleanup     time.Time
}

func newProjectViewDeduper(ttl, cleanupInterval time.Duration, maxEntries int, now func() time.Time) *projectViewDedupeCache {
	if now == nil {
		now = time.Now
	}
	return &projectViewDedupeCache{
		entries:         make(map[string]time.Time),
		ttl:             ttl,
		cleanupInterval: cleanupInterval,
		maxEntries:      maxEntries,
		now:             now,
		lastCleanup:     now(),
	}
}

func (deduper *projectViewDedupeCache) claim(key string) bool {
	now := deduper.now()
	deduper.mu.Lock()
	defer deduper.mu.Unlock()

	if now.Sub(deduper.lastCleanup) >= deduper.cleanupInterval {
		deduper.cleanupExpiredLocked(now)
		deduper.lastCleanup = now
	}
	if expiresAt, exists := deduper.entries[key]; exists {
		if now.Before(expiresAt) {
			return false
		}
		delete(deduper.entries, key)
	}
	if len(deduper.entries) >= deduper.maxEntries {
		deduper.evictOverflowLocked(now)
	}
	deduper.entries[key] = now.Add(deduper.ttl)
	return true
}

func (deduper *projectViewDedupeCache) release(key string) {
	deduper.mu.Lock()
	delete(deduper.entries, key)
	deduper.mu.Unlock()
}

func (deduper *projectViewDedupeCache) size() int {
	deduper.mu.Lock()
	defer deduper.mu.Unlock()
	return len(deduper.entries)
}

func (deduper *projectViewDedupeCache) cleanupExpiredLocked(now time.Time) {
	for key, expiresAt := range deduper.entries {
		if !now.Before(expiresAt) {
			delete(deduper.entries, key)
		}
	}
}

func (deduper *projectViewDedupeCache) evictOverflowLocked(now time.Time) {
	for key, expiresAt := range deduper.entries {
		if !now.Before(expiresAt) {
			delete(deduper.entries, key)
		}
	}
	if len(deduper.entries) < deduper.maxEntries {
		return
	}
	var oldestKey string
	var oldestExpiry time.Time
	for key, expiresAt := range deduper.entries {
		if oldestKey == "" || expiresAt.Before(oldestExpiry) {
			oldestKey = key
			oldestExpiry = expiresAt
		}
	}
	delete(deduper.entries, oldestKey)
}

var projectViewDeduper = newProjectViewDeduper(
	projectViewDedupWindow,
	projectViewDedupCleanupPeriod,
	projectViewDedupMaxEntries,
	time.Now,
)

type ProjectLikeResult struct {
	Liked     bool
	LikeCount int64
}

type ProjectViewResult struct {
	Counted   bool
	ViewCount int64
}

func LikeProject(projectID, userID int) (ProjectLikeResult, error) {
	var result ProjectLikeResult
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		var project model.Project
		if err := model.LockProjectForUpdate(tx).
			Where("publication_status = ?", model.ProjectPublicationStatusPublished).
			First(&project, projectID).Error; err != nil {
			return err
		}

		var existing model.ProjectLike
		existingErr := tx.Unscoped().
			Where("project_id = ? AND user_id = ?", projectID, userID).
			First(&existing).Error
		changed := false
		switch {
		case errors.Is(existingErr, gorm.ErrRecordNotFound):
			like := model.ProjectLike{ProjectId: projectID, UserId: userID}
			if err := tx.Create(&like).Error; err != nil {
				return err
			}
			changed = true
		case existingErr != nil:
			return existingErr
		case existing.DeletedAt.Valid:
			restored := tx.Unscoped().
				Model(&model.ProjectLike{}).
				Where("id = ? AND deleted_at IS NOT NULL", existing.Id).
				UpdateColumn("deleted_at", nil)
			if restored.Error != nil {
				return restored.Error
			}
			changed = restored.RowsAffected > 0
		}

		if changed {
			if err := tx.Model(&model.Project{}).
				Where("id = ?", projectID).
				UpdateColumn("like_count", gorm.Expr("like_count + ?", 1)).Error; err != nil {
				return err
			}
		}

		var current model.Project
		if err := tx.Select("like_count").First(&current, projectID).Error; err != nil {
			return err
		}
		result = ProjectLikeResult{Liked: true, LikeCount: current.LikeCount}
		return nil
	})
	return result, err
}

func ProjectLikedByUser(projectID, userID int) (bool, error) {
	if userID <= 0 {
		return false, nil
	}
	var count int64
	if err := model.DB.Model(&model.ProjectLike{}).
		Where("project_id = ? AND user_id = ?", projectID, userID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func UnlikeProject(projectID, userID int) (ProjectLikeResult, error) {
	var result ProjectLikeResult
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		var project model.Project
		if err := model.LockProjectForUpdate(tx).
			Where("publication_status = ?", model.ProjectPublicationStatusPublished).
			First(&project, projectID).Error; err != nil {
			return err
		}

		deleted := tx.Unscoped().
			Where("project_id = ? AND user_id = ?", projectID, userID).
			Delete(&model.ProjectLike{})
		if deleted.Error != nil {
			return deleted.Error
		}
		if deleted.RowsAffected > 0 {
			if err := tx.Model(&model.Project{}).
				Where("id = ?", projectID).
				UpdateColumn("like_count", gorm.Expr("CASE WHEN like_count > 0 THEN like_count - 1 ELSE 0 END")).Error; err != nil {
				return err
			}
		}

		var current model.Project
		if err := tx.Select("like_count").First(&current, projectID).Error; err != nil {
			return err
		}
		result = ProjectLikeResult{Liked: false, LikeCount: current.LikeCount}
		return nil
	})
	return result, err
}

func RecordProjectView(projectID int, viewerKey string) (ProjectViewResult, error) {
	viewerKey = strings.TrimSpace(viewerKey)
	if viewerKey == "" {
		viewerKey = "anonymous"
	}
	dedupKey := fmt.Sprintf("%d:%s", projectID, viewerKey)
	if !projectViewDeduper.claim(dedupKey) {
		viewCount, err := getPublishedProjectViewCount(projectID)
		return ProjectViewResult{Counted: false, ViewCount: viewCount}, err
	}

	updated := model.DB.Model(&model.Project{}).
		Where("id = ? AND publication_status = ?", projectID, model.ProjectPublicationStatusPublished).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", 1))
	if updated.Error != nil {
		projectViewDeduper.release(dedupKey)
		return ProjectViewResult{}, updated.Error
	}
	if updated.RowsAffected == 0 {
		projectViewDeduper.release(dedupKey)
		return ProjectViewResult{}, gorm.ErrRecordNotFound
	}

	viewCount, err := getPublishedProjectViewCount(projectID)
	if err != nil {
		return ProjectViewResult{}, err
	}
	return ProjectViewResult{Counted: true, ViewCount: viewCount}, nil
}

func getPublishedProjectViewCount(projectID int) (int64, error) {
	var project model.Project
	if err := model.DB.
		Select("view_count").
		Where("publication_status = ?", model.ProjectPublicationStatusPublished).
		First(&project, projectID).Error; err != nil {
		return 0, err
	}
	return project.ViewCount, nil
}
