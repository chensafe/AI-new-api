package model

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"

	sqlitedriver "github.com/glebarez/go-sqlite"
	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
	"gorm.io/gorm"
)

const projectCategoryNameMaxLength = 80

var (
	ErrProjectCategoryNameRequired = errors.New("project category name is required")
	ErrProjectCategoryNameTooLong  = errors.New("project category name is too long")
	ErrProjectCategoryNameExists   = errors.New("project category name already exists")
	ErrProjectCategoryInUse        = errors.New("project category is still in use")
	projectCategoryNameFolder      = cases.Fold()
)

func NormalizeProjectCategoryName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

// ProjectCategoryNameKey is a fixed-width SHA-256 key over the NFKC-normalized,
// whitespace-collapsed, case-folded name. Accent folding is intentionally not
// applied, so "Cafe" and "Café" remain distinct.
func ProjectCategoryNameKey(name string) string {
	canonical := projectCategoryNameFolder.String(norm.NFKC.String(NormalizeProjectCategoryName(name)))
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:])
}

func migrateProjectCategoryNameKey(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable(&ProjectCategory{}) {
		return nil
	}
	if !db.Migrator().HasColumn(&ProjectCategory{}, "NameKey") {
		if err := db.Migrator().AddColumn(&ProjectCategory{}, "NameKey"); err != nil {
			return err
		}
	}
	var categories []ProjectCategory
	if err := db.Unscoped().
		Select("id", "name", "name_key", "deleted_at").
		Order("id ASC").
		Find(&categories).Error; err != nil {
		return err
	}
	if projectCategoryMigrationComplete(db, categories) {
		return nil
	}
	if db.Migrator().HasIndex(&ProjectCategory{}, "idx_project_categories_name_key") {
		if err := db.Migrator().DropIndex(&ProjectCategory{}, "idx_project_categories_name_key"); err != nil {
			return err
		}
	}
	groups := make(map[string][]ProjectCategory, len(categories))
	for _, category := range categories {
		nameKey := ProjectCategoryNameKey(category.Name)
		groups[nameKey] = append(groups[nameKey], category)
		if err := db.Unscoped().
			Model(&ProjectCategory{}).
			Where("id = ?", category.Id).
			UpdateColumn("name_key", nameKey).Error; err != nil {
			return err
		}
	}
	if db.Migrator().HasTable(&Project{}) {
		for _, duplicated := range groups {
			if len(duplicated) < 2 {
				continue
			}
			canonicalID, duplicateIDs := projectCategoryMigrationCanonicalIDs(duplicated)
			if err := db.Unscoped().
				Model(&Project{}).
				Where("category_id IN ?", duplicateIDs).
				UpdateColumn("category_id", canonicalID).Error; err != nil {
				return err
			}
		}
	}
	var duplicateCategoryIDs []int
	for _, duplicated := range groups {
		if len(duplicated) < 2 {
			continue
		}
		_, duplicateIDs := projectCategoryMigrationCanonicalIDs(duplicated)
		duplicateCategoryIDs = append(duplicateCategoryIDs, duplicateIDs...)
	}
	if len(duplicateCategoryIDs) > 0 {
		if err := db.Unscoped().
			Where("id IN ?", duplicateCategoryIDs).
			Delete(&ProjectCategory{}).Error; err != nil {
			return err
		}
	}
	for _, indexName := range projectCategoryLegacyNameIndexes(db) {
		if !db.Migrator().HasIndex(&ProjectCategory{}, indexName) {
			continue
		}
		if err := db.Migrator().DropIndex(&ProjectCategory{}, indexName); err != nil {
			return err
		}
	}
	return nil
}

func projectCategoryMigrationComplete(db *gorm.DB, categories []ProjectCategory) bool {
	if !db.Migrator().HasIndex(&ProjectCategory{}, "idx_project_categories_name_key") {
		return false
	}
	for _, indexName := range projectCategoryLegacyNameIndexes(db) {
		if db.Migrator().HasIndex(&ProjectCategory{}, indexName) {
			return false
		}
	}
	seen := make(map[string]struct{}, len(categories))
	for _, category := range categories {
		nameKey := ProjectCategoryNameKey(category.Name)
		if category.NameKey != nameKey {
			return false
		}
		if _, exists := seen[nameKey]; exists {
			return false
		}
		seen[nameKey] = struct{}{}
	}
	return true
}

func projectCategoryMigrationCanonicalIDs(categories []ProjectCategory) (int, []int) {
	canonicalID := categories[0].Id
	for _, category := range categories {
		if !category.DeletedAt.Valid {
			canonicalID = category.Id
			break
		}
	}
	duplicateIDs := make([]int, 0, len(categories)-1)
	for _, category := range categories {
		if category.Id != canonicalID {
			duplicateIDs = append(duplicateIDs, category.Id)
		}
	}
	return canonicalID, duplicateIDs
}

func projectCategoryLegacyNameIndexes(db *gorm.DB) []string {
	return []string{
		"idx_project_categories_name",
		"idx_" + db.NamingStrategy.TableName("ProjectCategory") + "_name",
	}
}

func validateProjectCategory(category *ProjectCategory) error {
	category.Name = NormalizeProjectCategoryName(category.Name)
	if category.Name == "" {
		return ErrProjectCategoryNameRequired
	}
	if utf8.RuneCountInString(category.Name) > projectCategoryNameMaxLength {
		return ErrProjectCategoryNameTooLong
	}
	category.NameKey = ProjectCategoryNameKey(category.Name)
	return nil
}

func (category *ProjectCategory) BeforeSave(_ *gorm.DB) error {
	return validateProjectCategory(category)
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
	exists, err := projectCategoryNameKeyExists(DB, category.NameKey, 0)
	if err != nil {
		return err
	}
	if exists {
		return ErrProjectCategoryNameExists
	}
	if err := DB.Create(category).Error; err != nil {
		exists, countErr := projectCategoryNameKeyExists(DB, category.NameKey, 0)
		if (countErr == nil && exists) || isProjectCategoryNameKeyConflict(err) {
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
	if category.Id <= 0 {
		return gorm.ErrRecordNotFound
	}
	return DB.Transaction(func(tx *gorm.DB) error {
		var existing ProjectCategory
		if err := lockForUpdate(tx).First(&existing, category.Id).Error; err != nil {
			return err
		}
		exists, err := projectCategoryNameKeyExists(tx, category.NameKey, category.Id)
		if err != nil {
			return err
		}
		if exists {
			return ErrProjectCategoryNameExists
		}
		var result *gorm.DB
		updateErr := tx.Transaction(func(updateTx *gorm.DB) error {
			result = updateTx.Model(&existing).
				Select("name", "name_key", "description", "sort_order", "enabled").
				Updates(category)
			return result.Error
		})
		if updateErr != nil {
			exists, countErr := projectCategoryNameKeyExists(tx, category.NameKey, category.Id)
			if (countErr == nil && exists) || isProjectCategoryNameKeyConflict(updateErr) {
				return ErrProjectCategoryNameExists
			}
			return updateErr
		}
		if result.RowsAffected == 0 {
			var count int64
			if err := tx.Model(&ProjectCategory{}).Where("id = ?", category.Id).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return gorm.ErrRecordNotFound
			}
		}
		return nil
	})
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

func projectCategoryNameKeyExists(tx *gorm.DB, nameKey string, excludeID int) (bool, error) {
	query := tx.Unscoped().Model(&ProjectCategory{}).Where("name_key = ?", nameKey)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func isProjectCategoryNameKeyConflict(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		return mysqlErr.Number == 1062
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	var sqliteErr *sqlitedriver.Error
	if errors.As(err, &sqliteErr) {
		return sqliteErr.Code() == 2067
	}
	return false
}
