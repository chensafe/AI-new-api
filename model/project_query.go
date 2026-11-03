package model

import (
	"slices"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
	"gorm.io/gorm"
)

var projectTextFolder = cases.Fold()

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

func normalizeProjectCanonicalText(value string) string {
	return strings.Join(strings.Fields(projectTextFolder.String(norm.NFKC.String(value))), " ")
}

func projectTextListKey(value string) string {
	tokens := make([]string, 0)
	for token := range strings.SplitSeq(value, ",") {
		if token = normalizeProjectCanonicalText(token); token != "" {
			tokens = append(tokens, token)
		}
	}
	if len(tokens) == 0 {
		return ""
	}
	slices.Sort(tokens)
	tokens = slices.Compact(tokens)
	return "," + strings.Join(tokens, ",") + ","
}

func projectSearchText(project *Project) string {
	return normalizeProjectCanonicalText(strings.Join([]string{
		project.Title,
		project.Summary,
		project.Description,
		project.TechStack,
		project.Tags,
	}, "\n"))
}

func (project *Project) refreshSearchFields() {
	project.SearchText = projectSearchText(project)
	project.TechStackKey = projectTextListKey(project.TechStack)
	project.TagsKey = projectTextListKey(project.Tags)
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
	if search := normalizeProjectCanonicalText(options.Search); search != "" {
		query = query.Where("search_text LIKE ? ESCAPE '!'", "%"+escapeProjectLike(search)+"%")
	}
	if options.CategoryId > 0 {
		query = query.Where("category_id = ?", options.CategoryId)
	}
	query = filterProjectTextList(query, "tech_stack_key", options.Technology)
	query = filterProjectTextList(query, "tags_key", options.Tag)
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
	value = normalizeProjectCanonicalText(value)
	if value == "" {
		return query
	}
	return query.Where(
		column+" LIKE ? ESCAPE '!'",
		"%,"+escapeProjectLike(value)+",%",
	)
}

func escapeProjectLike(value string) string {
	return strings.NewReplacer(
		"!", "!!",
		"%", "!%",
		"_", "!_",
	).Replace(value)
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

func migrateProjectSearchFields(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable(&Project{}) {
		return nil
	}
	for _, field := range []string{"SearchText", "TechStackKey", "TagsKey"} {
		if !db.Migrator().HasColumn(&Project{}, field) {
			if err := db.Migrator().AddColumn(&Project{}, field); err != nil {
				return err
			}
		}
	}

	var projects []Project
	if err := db.Unscoped().
		Select("id", "title", "summary", "description", "tech_stack", "tags", "search_text", "tech_stack_key", "tags_key").
		Order("id ASC").
		Find(&projects).Error; err != nil {
		return err
	}
	if projectSearchMigrationComplete(projects) {
		return nil
	}

	return db.Transaction(func(tx *gorm.DB) error {
		for i := range projects {
			project := &projects[i]
			project.refreshSearchFields()
			if err := tx.Unscoped().
				Model(&Project{}).
				Where("id = ?", project.Id).
				UpdateColumns(map[string]any{
					"search_text":    project.SearchText,
					"tech_stack_key": project.TechStackKey,
					"tags_key":       project.TagsKey,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func projectSearchMigrationComplete(projects []Project) bool {
	for i := range projects {
		project := projects[i]
		if project.SearchText != projectSearchText(&project) ||
			project.TechStackKey != projectTextListKey(project.TechStack) ||
			project.TagsKey != projectTextListKey(project.Tags) {
			return false
		}
	}
	return true
}
