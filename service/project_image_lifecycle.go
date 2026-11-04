package service

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"gorm.io/gorm"
)

const projectImageOrphanGracePeriod = 24 * time.Hour

type ProjectImageCleanupResult struct {
	DeletedFiles int `json:"deleted_files"`
}

func CleanupOrphanProjectImages(ctx context.Context) (ProjectImageCleanupResult, error) {
	return cleanupProjectImagesAt(ctx, time.Now())
}

func cleanupProjectImagesAt(ctx context.Context, now time.Time) (ProjectImageCleanupResult, error) {
	result := ProjectImageCleanupResult{}
	cutoff := now.Add(-projectImageOrphanGracePeriod)
	uploads, err := model.ListProjectImageUploads()
	if err != nil {
		return result, err
	}

	tracked := make(map[string]struct{}, len(uploads))
	for i := range uploads {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		upload := uploads[i]
		tracked[upload.Filename] = struct{}{}
		if upload.UpdatedAt >= cutoff.Unix() {
			continue
		}
		references, err := projectImageReferenceCount(upload.Filename)
		if err != nil {
			return result, err
		}
		if references > 0 {
			if upload.Status != model.ProjectImageUploadStatusAttached {
				if err := model.UpdateProjectImageUploadStatus(
					model.DB,
					[]string{upload.Filename},
					model.ProjectImageUploadStatusAttached,
					now.Unix(),
				); err != nil {
					return result, err
				}
			}
			continue
		}
		if err := DeleteProjectImageFile(upload.Filename); err != nil {
			return result, err
		}
		if err := model.DeleteProjectImageUpload(upload.Id); err != nil {
			return result, err
		}
		result.DeletedFiles++
	}

	directory, err := trustedProjectImageDirectory(false)
	if errors.Is(err, fs.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return result, err
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		filename := entry.Name()
		if !IsProjectImageFilename(filename) || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		if _, exists := tracked[filename]; exists {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return result, err
		}
		if !info.Mode().IsRegular() || !info.ModTime().Before(cutoff) {
			continue
		}
		references, err := projectImageReferenceCount(filename)
		if err != nil {
			return result, err
		}
		if references > 0 {
			continue
		}
		if err := DeleteProjectImageFile(filename); err != nil {
			return result, err
		}
		result.DeletedFiles++
	}
	return result, nil
}

func markProjectImagesAttached(tx *gorm.DB, images []model.ProjectImage) error {
	filenames := projectImageFilenamesFromURLs(projectImageURLs(images))
	if len(filenames) == 0 {
		return nil
	}
	return model.UpdateProjectImageUploadStatus(
		tx,
		filenames,
		model.ProjectImageUploadStatusAttached,
		common.GetTimestamp(),
	)
}

func collectUnreferencedProjectImageUploads(tx *gorm.DB, urls []string) ([]model.ProjectImageUpload, error) {
	filenames := projectImageFilenamesFromURLs(urls)
	uploads, err := model.FindProjectImageUploadsByFilenames(tx, filenames)
	if err != nil {
		return nil, err
	}
	pending := make([]model.ProjectImageUpload, 0, len(uploads))
	attachedFilenames := make([]string, 0, len(uploads))
	for _, upload := range uploads {
		references, err := projectImageReferenceCountWithDB(tx, upload.Filename)
		if err != nil {
			return nil, err
		}
		if references > 0 {
			attachedFilenames = append(attachedFilenames, upload.Filename)
			continue
		}
		pending = append(pending, upload)
	}
	if len(attachedFilenames) > 0 {
		if err := model.UpdateProjectImageUploadStatus(
			tx,
			attachedFilenames,
			model.ProjectImageUploadStatusAttached,
			common.GetTimestamp(),
		); err != nil {
			return nil, err
		}
	}
	if len(pending) == 0 {
		return nil, nil
	}
	pendingFilenames := make([]string, 0, len(pending))
	for _, upload := range pending {
		pendingFilenames = append(pendingFilenames, upload.Filename)
	}
	if err := model.UpdateProjectImageUploadStatus(
		tx,
		pendingFilenames,
		model.ProjectImageUploadStatusPending,
		common.GetTimestamp(),
	); err != nil {
		return nil, err
	}
	return pending, nil
}

func deleteProjectImageUploads(uploads []model.ProjectImageUpload) {
	for _, upload := range uploads {
		if err := DeleteProjectImageFile(upload.Filename); err != nil {
			common.SysError(common.LogText(
				"failed to delete project image file filename=%q error=%q",
				upload.Filename,
				err.Error(),
			))
			continue
		}
		if err := model.DeleteProjectImageUpload(upload.Id); err != nil {
			common.SysError(common.LogText(
				"failed to delete project image upload metadata id=%d error=%q",
				upload.Id,
				err.Error(),
			))
		}
	}
}

func projectImageReferenceCount(filename string) (int64, error) {
	return projectImageReferenceCountWithDB(model.DB, filename)
}

func projectImageReferenceCountWithDB(db *gorm.DB, filename string) (int64, error) {
	var count int64
	err := db.Model(&model.ProjectImage{}).
		Where("url = ?", ProjectImageURL(filename)).
		Count(&count).Error
	return count, err
}

func projectImageFilenamesFromURLs(urls []string) []string {
	filenames := make([]string, 0, len(urls))
	seen := make(map[string]struct{}, len(urls))
	for _, value := range urls {
		filename, ok := ProjectImageFilenameFromURL(value)
		if !ok {
			continue
		}
		if _, exists := seen[filename]; exists {
			continue
		}
		seen[filename] = struct{}{}
		filenames = append(filenames, filename)
	}
	return filenames
}

func projectImageURLs(images []model.ProjectImage) []string {
	urls := make([]string, 0, len(images))
	for _, image := range images {
		urls = append(urls, image.Url)
	}
	return urls
}
