package model

import (
	"errors"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
)

const projectCategoryNameMaxLength = 80

var (
	ErrProjectCategoryNameRequired = errors.New("project category name is required")
	ErrProjectCategoryNameTooLong  = errors.New("project category name is too long")
	ErrProjectCategoryNameExists   = errors.New("project category name already exists")
	ErrProjectCategoryInUse        = errors.New("project category is still in use")
)

func NormalizeProjectCategoryName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

func validateProjectCategory(category *ProjectCategory) error {
	category.Name = NormalizeProjectCategoryName(category.Name)
	if category.Name == "" {
		return ErrProjectCategoryNameRequired
	}
	if utf8.RuneCountInString(category.Name) > projectCategoryNameMaxLength {
		return ErrProjectCategoryNameTooLong
	}
	return nil
}

func ListProjectCategories() ([]ProjectCategory, error) {
	var categories []ProjectCategory
	err := DB.Order("sort_order ASC, id ASC").Find(&categories).Error
	return categories, err
}

func GetProjectCategoryById(id int) (*ProjectCategory, error) {
	var category ProjectCategory
	if err := DB.First(&category, id).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func CreateProjectCategory(category *ProjectCategory) error {
	if err := validateProjectCategory(category); err != nil {
		return err
	}
	var existing ProjectCategory
	err := DB.Unscoped().Where("name = ?", category.Name).First(&existing).Error
	if err == nil {
		return ErrProjectCategoryNameExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if err := DB.Create(category).Error; err != nil {
		var count int64
		if countErr := DB.Unscoped().Model(&ProjectCategory{}).Where("name = ?", category.Name).Count(&count).Error; countErr == nil && count > 0 {
			return ErrProjectCategoryNameExists
		}
		return err
	}
	return nil
}

func UpdateProjectCategory(category *ProjectCategory) error {
	if err := validateProjectCategory(category); err != nil {
		return err
	}
	var count int64
	if err := DB.Unscoped().
		Model(&ProjectCategory{}).
		Where("name = ? AND id <> ?", category.Name, category.Id).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrProjectCategoryNameExists
	}
	return DB.Model(&ProjectCategory{}).
		Where("id = ?", category.Id).
		Select("name", "description", "sort_order", "enabled").
		Updates(category).Error
}

func DeleteProjectCategory(id int) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		var category ProjectCategory
		if err := lockForUpdate(tx).First(&category, id).Error; err != nil {
			return err
		}
		var projectCount int64
		if err := tx.Unscoped().
			Model(&Project{}).
			Where("category_id = ?", id).
			Count(&projectCount).Error; err != nil {
			return err
		}
		if projectCount > 0 {
			return ErrProjectCategoryInUse
		}
		return tx.Unscoped().Delete(&category).Error
	})
}
