package service

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"slices"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"gorm.io/gorm"
)

const projectImageOrphanGracePeriod = 24 * time.Hour

var ErrProjectImageUnavailable = errors.New("project image is unavailable")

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
	for _, candidate := range uploads {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		tracked[candidate.Filename] = struct{}{}
		var deleting *model.ProjectImageUpload
		err := model.DB.Transaction(func(tx *gorm.DB) error {
			var upload model.ProjectImageUpload
			if err := model.LockProjectImageUploadByID(tx, candidate.Id).First(&upload).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil
				}
				return err
			}
			if upload.Status != model.ProjectImageUploadStatusDeleting && upload.UpdatedAt >= cutoff.Unix() {
				return nil
			}
			references, err := projectImageReferenceCountWithDB(tx, upload.Filename)
			if err != nil {
				return err
			}
			if references > 0 {
				if upload.Status != model.ProjectImageUploadStatusAttached {
					return model.UpdateProjectImageUploadStatus(
						tx,
						[]string{upload.Filename},
						model.ProjectImageUploadStatusAttached,
						now.Unix(),
					)
				}
				return nil
			}
			if err := model.UpdateProjectImageUploadStatus(
				tx,
				[]string{upload.Filename},
				model.ProjectImageUploadStatusDeleting,
				now.Unix(),
			); err != nil {
				return err
			}
			upload.Status = model.ProjectImageUploadStatusDeleting
			deleting = &upload
			return nil
		})
		if err != nil {
			return result, err
		}
		if deleting != nil {
			result.DeletedFiles += deleteProjectImageUploads([]model.ProjectImageUpload{*deleting})
		}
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

func markProjectImageReferencesAttached(tx *gorm.DB, urls []string) error {
	filenames := projectImageFilenamesFromURLs(urls)
	slices.Sort(filenames)
	for _, filename := range filenames {
		var upload model.ProjectImageUpload
		if err := model.LockProjectImageUploadByFilename(tx, filename).First(&upload).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProjectImageUnavailable
			}
			return err
		}
		if upload.Status == model.ProjectImageUploadStatusDeleting {
			return ErrProjectImageUnavailable
		}
		if upload.Status != model.ProjectImageUploadStatusAttached {
			if err := model.UpdateProjectImageUploadStatus(
				tx,
				[]string{filename},
				model.ProjectImageUploadStatusAttached,
				common.GetTimestamp(),
			); err != nil {
				return err
			}
		}
	}
	return nil
}

func markProjectImageReferencesDeleting(tx *gorm.DB, urls []string) ([]model.ProjectImageUpload, error) {
	filenames := projectImageFilenamesFromURLs(urls)
	slices.Sort(filenames)
	deleting := make([]model.ProjectImageUpload, 0, len(filenames))
	for _, filename := range filenames {
		var upload model.ProjectImageUpload
		if err := model.LockProjectImageUploadByFilename(tx, filename).First(&upload).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return nil, err
		}
		references, err := projectImageReferenceCountWithDB(tx, filename)
		if err != nil {
			return nil, err
		}
		if references > 0 {
			if upload.Status != model.ProjectImageUploadStatusAttached {
				if err := model.UpdateProjectImageUploadStatus(
					tx,
					[]string{filename},
					model.ProjectImageUploadStatusAttached,
					common.GetTimestamp(),
				); err != nil {
					return nil, err
				}
			}
			continue
		}
		if upload.Status != model.ProjectImageUploadStatusDeleting {
			if err := model.UpdateProjectImageUploadStatus(
				tx,
				[]string{filename},
				model.ProjectImageUploadStatusDeleting,
				common.GetTimestamp(),
			); err != nil {
				return nil, err
			}
		}
		upload.Status = model.ProjectImageUploadStatusDeleting
		deleting = append(deleting, upload)
	}
	return deleting, nil
}

func deleteProjectImageUploads(uploads []model.ProjectImageUpload) int {
	deleted := 0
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
			continue
		}
		deleted++
	}
	return deleted
}

func projectImageReferenceCount(filename string) (int64, error) {
	return projectImageReferenceCountWithDB(model.DB, filename)
}

func projectImageReferenceCountWithDB(db *gorm.DB, filename string) (int64, error) {
	baseURL := ProjectImageURL(filename)
	queryURL := baseURL + "?%"
	var total int64
	for _, query := range []struct {
		model any
		where string
	}{
		{model: &model.Project{}, where: "cover_image_url = ? OR cover_image_url LIKE ?"},
		{model: &model.ProjectMember{}, where: "avatar_url = ? OR avatar_url LIKE ?"},
		{model: &model.ProjectImage{}, where: "url = ? OR url LIKE ?"},
	} {
		var count int64
		if err := db.Model(query.model).Where(query.where, baseURL, queryURL).Count(&count).Error; err != nil {
			return 0, err
		}
		total += count
	}
	return total, nil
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

func projectImageReferencesFromProject(project *model.Project, members []model.ProjectMember, images []model.ProjectImage) []string {
	urls := make([]string, 0, 1+len(members)+len(images))
	if project != nil {
		urls = append(urls, project.CoverImageUrl)
	}
	for _, member := range members {
		urls = append(urls, member.AvatarUrl)
	}
	for _, image := range images {
		urls = append(urls, image.Url)
	}
	return urls
}

func projectImageReferencesFromInput(coverImageURL string, members []ProjectMemberInput, images []ProjectImageInput) []string {
	urls := make([]string, 0, 1+len(members)+len(images))
	urls = append(urls, coverImageURL)
	for _, member := range members {
		urls = append(urls, member.AvatarUrl)
	}
	for _, image := range images {
		urls = append(urls, image.Url)
	}
	return urls
}
