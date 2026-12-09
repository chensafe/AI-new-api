package model

import "gorm.io/gorm"

func CreateProjectImageUpload(upload *ProjectImageUpload) error {
	return DB.Create(upload).Error
}

func LockProjectImageUploadByID(tx *gorm.DB, id int) *gorm.DB {
	return lockForUpdate(tx).Where("id = ?", id)
}

func LockProjectImageUploadByFilename(tx *gorm.DB, filename string) *gorm.DB {
	return lockForUpdate(tx).Where("filename = ?", filename)
}

func FindProjectImageUploadsByFilenames(db *gorm.DB, filenames []string) ([]ProjectImageUpload, error) {
	if len(filenames) == 0 {
		return []ProjectImageUpload{}, nil
	}
	var uploads []ProjectImageUpload
	err := db.Where("filename IN ?", filenames).Find(&uploads).Error
	return uploads, err
}

func UpdateProjectImageUploadStatus(db *gorm.DB, filenames []string, status ProjectImageUploadStatus, updatedAt int64) error {
	if len(filenames) == 0 {
		return nil
	}
	return db.Model(&ProjectImageUpload{}).
		Where("filename IN ?", filenames).
		Updates(map[string]any{
			"status":     status,
			"updated_at": updatedAt,
		}).Error
}

func ListProjectImageUploads() ([]ProjectImageUpload, error) {
	var uploads []ProjectImageUpload
	err := DB.Order("id ASC").Find(&uploads).Error
	return uploads, err
}

func DeleteProjectImageUpload(id int) error {
	return DB.Delete(&ProjectImageUpload{}, id).Error
}
