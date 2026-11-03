package model

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

type ProjectListOptions struct {
	Search            string
	CategoryId        int
	Technology        string
	Tag               string
	DevelopmentStatus ProjectDevelopmentStatus
	Sort              string
	Page              int
	PageSize          int
}

func ListPublishedProjects(options ProjectListOptions) ([]Project, int64, error) {
	page := options.Page
	if page < 1 {
		page = 1
	}
	pageSize := options.PageSize
	if pageSize < 1 {
		pageSize = common.ItemsPerPage
	}
	if pageSize > 100 {
		pageSize = 100
	}

	query := DB.Model(&Project{}).
		Where("publication_status = ?", ProjectPublicationStatusPublished)
	if search := strings.ToLower(strings.TrimSpace(options.Search)); search != "" {
		like := "%" + search + "%"
		query = query.Where(
			"LOWER(title) LIKE ? OR LOWER(summary) LIKE ? OR LOWER(description) LIKE ? OR LOWER(tech_stack) LIKE ? OR LOWER(tags) LIKE ?",
			like, like, like, like, like,
		)
	}
	if options.CategoryId > 0 {
		query = query.Where("category_id = ?", options.CategoryId)
	}
	query = filterProjectTextList(query, "tech_stack", options.Technology)
	query = filterProjectTextList(query, "tags", options.Tag)
	if options.DevelopmentStatus != "" {
		query = query.Where("development_status = ?", options.DevelopmentStatus)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "created_at DESC, id DESC"
	switch strings.ToLower(strings.TrimSpace(options.Sort)) {
	case "likes":
		order = "like_count DESC, created_at DESC, id DESC"
	case "views":
		order = "view_count DESC, created_at DESC, id DESC"
	}

	var projects []Project
	err := query.
		Preload("Category").
		Preload("Members", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Order(order).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&projects).Error
	if err != nil {
		return nil, 0, err
	}
	return projects, total, nil
}

func filterProjectTextList(query *gorm.DB, column, value string) *gorm.DB {
	value = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(value)), " ", "")
	if value == "" {
		return query
	}
	normalizedColumn := "REPLACE(LOWER(" + column + "), ' ', '')"
	return query.Where(
		normalizedColumn+" = ? OR "+normalizedColumn+" LIKE ? OR "+normalizedColumn+" LIKE ? OR "+normalizedColumn+" LIKE ?",
		value,
		value+",%",
		"%,"+value,
		"%,"+value+",%",
	)
}

func GetPublishedProject(id int) (*Project, error) {
	var project Project
	err := DB.
		Preload("Owner", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "display_name")
		}).
		Preload("Category").
		Preload("Members", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Where("publication_status = ?", ProjectPublicationStatusPublished).
		First(&project, id).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func ListEnabledProjectCategories() ([]ProjectCategory, error) {
	var categories []ProjectCategory
	err := DB.
		Where("enabled = ?", true).
		Order("sort_order ASC, id ASC").
		Find(&categories).Error
	return categories, err
}
