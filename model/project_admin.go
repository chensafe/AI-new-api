/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/package model

import (
	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

type ProjectAdminListOptions struct {
	Search            string
	CategoryId        int
	PublicationStatus ProjectPublicationStatus
	DevelopmentStatus ProjectDevelopmentStatus
	Page              int
	PageSize          int
}

type ProjectAdminOverview struct {
	Total      int64 `json:"total"`
	Published  int64 `json:"published"`
	Draft      int64 `json:"draft"`
	Unlisted   int64 `json:"unlisted"`
	Recruiting int64 `json:"recruiting"`
	Likes      int64 `json:"likes"`
	Views      int64 `json:"views"`
}

func ListAdminProjects(options ProjectAdminListOptions) ([]Project, int64, error) {
	page := max(options.Page, 1)
	pageSize := options.PageSize
	if pageSize < 1 {
		pageSize = common.ItemsPerPage
	}
	pageSize = min(pageSize, 100)

	query := DB.Model(&Project{})
	if search := normalizeProjectCanonicalText(options.Search); search != "" {
		query = query.Where("search_text LIKE ? ESCAPE '!'", "%"+escapeProjectLike(search)+"%")
	}
	if options.CategoryId > 0 {
		query = query.Where("category_id = ?", options.CategoryId)
	}
	if options.PublicationStatus != "" {
		query = query.Where("publication_status = ?", options.PublicationStatus)
	}
	if options.DevelopmentStatus != "" {
		query = query.Where("development_status = ?", options.DevelopmentStatus)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var projects []Project
	err := query.
		Select(
			"id", "owner_id", "category_id", "title", "summary",
			"publication_status", "development_status", "like_count", "view_count",
			"created_at", "updated_at",
		).
		Preload("Owner", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "display_name")
		}).
		Preload("Category").
		Order("updated_at DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&projects).Error
	if err != nil {
		return nil, 0, err
	}
	return projects, total, nil
}

func GetProjectAdminOverview() (ProjectAdminOverview, error) {
	overview := ProjectAdminOverview{}
	counts := []struct {
		target *int64
		query  *gorm.DB
	}{
		{&overview.Total, DB.Model(&Project{})},
		{&overview.Published, DB.Model(&Project{}).Where("publication_status = ?", ProjectPublicationStatusPublished)},
		{&overview.Draft, DB.Model(&Project{}).Where("publication_status = ?", ProjectPublicationStatusDraft)},
		{&overview.Unlisted, DB.Model(&Project{}).Where("publication_status = ?", ProjectPublicationStatusUnlisted)},
		{&overview.Recruiting, DB.Model(&Project{}).Where("development_status = ?", ProjectDevelopmentStatusRecruiting)},
	}
	for _, count := range counts {
		if err := count.query.Count(count.target).Error; err != nil {
			return overview, err
		}
	}
	var engagement struct {
		Likes int64
		Views int64
	}
	if err := DB.Model(&Project{}).
		Select("COALESCE(SUM(like_count), 0) AS likes, COALESCE(SUM(view_count), 0) AS views").
		Scan(&engagement).Error; err != nil {
		return overview, err
	}
	overview.Likes = engagement.Likes
	overview.Views = engagement.Views
	return overview, nil
}
