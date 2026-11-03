package service

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const projectViewDedupWindow = 5 * time.Minute

var (
	projectViewDedupMu sync.Mutex
	projectViewDedup   = make(map[string]int64)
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

		like := model.ProjectLike{ProjectId: projectID, UserId: userID}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&like).Error; err != nil {
			return err
		}
		inserted := like.Id > 0
		if !inserted {
			var existing model.ProjectLike
			if err := tx.Unscoped().
				Where("project_id = ? AND user_id = ?", projectID, userID).
				First(&existing).Error; err != nil {
				return err
			}
			if existing.DeletedAt.Valid {
				restored := tx.Unscoped().
					Model(&model.ProjectLike{}).
					Where("id = ? AND deleted_at IS NOT NULL", existing.Id).
					UpdateColumn("deleted_at", nil)
				if restored.Error != nil {
					return restored.Error
				}
				inserted = restored.RowsAffected > 0
			}
		}

		if inserted {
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
	if !claimProjectView(dedupKey) {
		viewCount, err := getPublishedProjectViewCount(projectID)
		return ProjectViewResult{Counted: false, ViewCount: viewCount}, err
	}

	updated := model.DB.Model(&model.Project{}).
		Where("id = ? AND publication_status = ?", projectID, model.ProjectPublicationStatusPublished).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", 1))
	if updated.Error != nil {
		releaseProjectViewClaim(dedupKey)
		return ProjectViewResult{}, updated.Error
	}
	if updated.RowsAffected == 0 {
		releaseProjectViewClaim(dedupKey)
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

func claimProjectView(key string) bool {
	now := time.Now().Unix()
	windowSeconds := int64(projectViewDedupWindow / time.Second)
	projectViewDedupMu.Lock()
	defer projectViewDedupMu.Unlock()

	for existingKey, seenAt := range projectViewDedup {
		if now-seenAt >= windowSeconds {
			delete(projectViewDedup, existingKey)
		}
	}
	if seenAt, exists := projectViewDedup[key]; exists && now-seenAt < windowSeconds {
		return false
	}
	projectViewDedup[key] = now
	return true
}

func releaseProjectViewClaim(key string) {
	projectViewDedupMu.Lock()
	delete(projectViewDedup, key)
	projectViewDedupMu.Unlock()
}
