package model

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	gomysql "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func TestProjectModelConstants(t *testing.T) {
	assert.Equal(t, ProjectPublicationStatus("draft"), ProjectPublicationStatusDraft)
	assert.Equal(t, ProjectPublicationStatus("published"), ProjectPublicationStatusPublished)
	assert.Equal(t, ProjectPublicationStatus("unlisted"), ProjectPublicationStatusUnlisted)
	assert.Equal(t, ProjectDevelopmentStatus("recruiting"), ProjectDevelopmentStatusRecruiting)
	assert.Equal(t, ProjectDevelopmentStatus("developing"), ProjectDevelopmentStatusDeveloping)
	assert.Equal(t, ProjectDevelopmentStatus("maintained"), ProjectDevelopmentStatusMaintained)
	assert.Equal(t, ProjectDevelopmentStatus("archived"), ProjectDevelopmentStatusArchived)
}

func TestProjectCategoryNameKeyCanonicalization(t *testing.T) {
	assert.Equal(t, "ＡＩ Tools", NormalizeProjectCategoryName("  ＡＩ   Tools  "))
	assert.Len(t, ProjectCategoryNameKey("  ＡＩ   Tools  "), 64)
	assert.Equal(t, ProjectCategoryNameKey("Tools"), ProjectCategoryNameKey("ＴＯＯＬＳ"))
	assert.Equal(t, ProjectCategoryNameKey("Tools"), ProjectCategoryNameKey("  tOoLS  "))
	assert.NotEqual(t, ProjectCategoryNameKey("Cafe"), ProjectCategoryNameKey("Café"), "accent folding is intentionally not applied")
}

func TestProjectCategoryNameKeyMaxLengthUnicode(t *testing.T) {
	db := openProjectTestDB(t, "sqlite")
	migrateProjectTestModels(t, db)
	name := strings.Repeat("\u0390", projectCategoryNameMaxLength)
	category := ProjectCategory{Name: name, Enabled: true}
	require.NoError(t, db.Create(&category).Error)

	var stored ProjectCategory
	require.NoError(t, db.First(&stored, category.Id).Error)
	assert.Equal(t, name, stored.Name)
	assert.Len(t, stored.NameKey, 64)
}

type legacyProjectCategory struct {
	Id          int            `gorm:"primaryKey"`
	Name        string         `gorm:"size:80;not null;uniqueIndex"`
	Description string         `gorm:"type:text"`
	SortOrder   int            `gorm:"not null;default:0;index"`
	Enabled     bool           `gorm:"not null"`
	CreatedAt   int64          `gorm:"autoCreateTime"`
	UpdatedAt   int64          `gorm:"autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

var legacyProjectCategoryTableName string

func (legacyProjectCategory) TableName() string {
	return legacyProjectCategoryTableName
}

func TestProjectCategoryNameKeyMigration(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := openProjectTestDB(t, dialect)
			legacyProjectCategoryTableName = db.NamingStrategy.TableName("ProjectCategory")
			require.NoError(t, db.AutoMigrate(&legacyProjectCategory{}))
			legacyNameIndex := "idx_" + legacyProjectCategoryTableName + "_name"
			require.True(t, db.Migrator().HasIndex(&legacyProjectCategory{}, legacyNameIndex))
			require.NoError(t, db.Create(&legacyProjectCategory{Name: "Tools", Enabled: true}).Error)

			require.NoError(t, migrateProjectCategoryNameKey(db))
			for range 2 {
				require.NoError(t, db.AutoMigrate(&ProjectCategory{}))
			}

			var category ProjectCategory
			require.NoError(t, db.Unscoped().First(&category).Error)
			assert.Equal(t, ProjectCategoryNameKey("Tools"), category.NameKey)
			assert.Len(t, category.NameKey, 64)
			assert.True(t, db.Migrator().HasIndex(&ProjectCategory{}, "idx_project_categories_name_key"))
			assert.False(t, db.Migrator().HasIndex(&ProjectCategory{}, "idx_project_categories_name"))
			assert.False(t, db.Migrator().HasIndex(&ProjectCategory{}, legacyNameIndex))

			previousDB := DB
			DB = db
			t.Cleanup(func() { DB = previousDB })
			duplicate := ProjectCategory{Name: "tools", Enabled: true}
			assert.ErrorIs(t, CreateProjectCategory(&duplicate), ErrProjectCategoryNameExists)
		})
	}
}

type legacyProject struct {
	Id         int `gorm:"primaryKey"`
	CategoryId int `gorm:"not null;index"`
}

type legacyUnindexedProjectCategory struct {
	Id          int            `gorm:"primaryKey"`
	Name        string         `gorm:"size:80;not null"`
	Description string         `gorm:"type:text"`
	SortOrder   int            `gorm:"not null;default:0;index"`
	Enabled     bool           `gorm:"not null"`
	CreatedAt   int64          `gorm:"autoCreateTime"`
	UpdatedAt   int64          `gorm:"autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

var legacyUnindexedProjectCategoryTableName string

func (legacyUnindexedProjectCategory) TableName() string {
	return legacyUnindexedProjectCategoryTableName
}

var legacyProjectTableName string

func (legacyProject) TableName() string {
	return legacyProjectTableName
}

func TestProjectCategoryNameKeyMigrationDeduplicates(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := openProjectTestDB(t, dialect)
			legacyProjectCategoryTableName = db.NamingStrategy.TableName("ProjectCategory")
			legacyUnindexedProjectCategoryTableName = db.NamingStrategy.TableName("ProjectCategory")
			legacyProjectTableName = db.NamingStrategy.TableName("Project")
			require.NoError(t, db.AutoMigrate(&legacyUnindexedProjectCategory{}, &legacyProject{}))

			categories := []legacyUnindexedProjectCategory{
				{Name: "Tools", Enabled: true},
				{Name: "tools", Enabled: true},
				{Name: "Cafe", Enabled: true},
				{Name: "Café", Enabled: true},
			}
			require.NoError(t, db.Create(&categories).Error)
			projects := []legacyProject{
				{CategoryId: categories[0].Id},
				{CategoryId: categories[1].Id},
				{CategoryId: categories[2].Id},
				{CategoryId: categories[3].Id},
			}
			require.NoError(t, db.Create(&projects).Error)

			require.NoError(t, migrateProjectCategoryNameKey(db))
			for range 2 {
				require.NoError(t, db.AutoMigrate(&ProjectCategory{}))
			}
			require.NoError(t, migrateProjectCategoryNameKey(db))
			for range 2 {
				require.NoError(t, db.AutoMigrate(&ProjectCategory{}))
			}

			var storedCategories []ProjectCategory
			require.NoError(t, db.Unscoped().Order("id ASC").Find(&storedCategories).Error)
			require.Len(t, storedCategories, 3)
			assert.Equal(t, categories[0].Id, storedCategories[0].Id)
			assert.Equal(t, "Tools", storedCategories[0].Name)
			assert.Equal(t, ProjectCategoryNameKey("Tools"), storedCategories[0].NameKey)
			assert.Equal(t, ProjectCategoryNameKey("Cafe"), storedCategories[1].NameKey)
			assert.Equal(t, ProjectCategoryNameKey("Café"), storedCategories[2].NameKey)

			var storedProjects []legacyProject
			require.NoError(t, db.Unscoped().Order("id ASC").Find(&storedProjects).Error)
			require.Len(t, storedProjects, 4)
			assert.Equal(t, categories[0].Id, storedProjects[0].CategoryId)
			assert.Equal(t, categories[0].Id, storedProjects[1].CategoryId)
			assert.Equal(t, categories[2].Id, storedProjects[2].CategoryId)
			assert.Equal(t, categories[3].Id, storedProjects[3].CategoryId)
		})
	}
}

func TestProjectCategoryNameKeyMigrationPrefersActiveCanonical(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := openLegacyProjectCategoryMigrationDB(t, dialect)
			categories := []legacyUnindexedProjectCategory{
				{Name: "Tools", Enabled: true},
				{Name: "tools", Enabled: true},
			}
			require.NoError(t, db.Create(&categories).Error)
			require.NoError(t, db.Delete(&categories[0]).Error)
			projects := []legacyProject{
				{CategoryId: categories[0].Id},
				{CategoryId: categories[1].Id},
			}
			require.NoError(t, db.Create(&projects).Error)

			require.NoError(t, migrateProjectCategoryNameKey(db))
			require.NoError(t, db.AutoMigrate(&ProjectCategory{}))

			var storedCategories []ProjectCategory
			require.NoError(t, db.Unscoped().Order("id ASC").Find(&storedCategories).Error)
			require.Len(t, storedCategories, 1)
			assert.Equal(t, categories[1].Id, storedCategories[0].Id)
			assert.Equal(t, "tools", storedCategories[0].Name)
			assert.False(t, storedCategories[0].DeletedAt.Valid)

			var storedProjects []legacyProject
			require.NoError(t, db.Unscoped().Order("id ASC").Find(&storedProjects).Error)
			require.Len(t, storedProjects, 2)
			assert.Equal(t, categories[1].Id, storedProjects[0].CategoryId)
			assert.Equal(t, categories[1].Id, storedProjects[1].CategoryId)
		})
	}
}

func TestProjectCategoryNameKeyMigrationAllDuplicatesDeleted(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := openLegacyProjectCategoryMigrationDB(t, dialect)
			categories := []legacyUnindexedProjectCategory{
				{Name: "Tools", Enabled: true},
				{Name: "tools", Enabled: true},
			}
			require.NoError(t, db.Create(&categories).Error)
			require.NoError(t, db.Delete(&categories).Error)
			projects := []legacyProject{
				{CategoryId: categories[0].Id},
				{CategoryId: categories[1].Id},
			}
			require.NoError(t, db.Create(&projects).Error)

			require.NoError(t, migrateProjectCategoryNameKey(db))
			require.NoError(t, db.AutoMigrate(&ProjectCategory{}))

			var storedCategories []ProjectCategory
			require.NoError(t, db.Unscoped().Order("id ASC").Find(&storedCategories).Error)
			require.Len(t, storedCategories, 1)
			assert.Equal(t, categories[0].Id, storedCategories[0].Id)
			assert.Equal(t, "Tools", storedCategories[0].Name)
			assert.True(t, storedCategories[0].DeletedAt.Valid)

			var storedProjects []legacyProject
			require.NoError(t, db.Unscoped().Order("id ASC").Find(&storedProjects).Error)
			require.Len(t, storedProjects, 2)
			assert.Equal(t, categories[0].Id, storedProjects[0].CategoryId)
			assert.Equal(t, categories[0].Id, storedProjects[1].CategoryId)
		})
	}
}

func TestProjectCategoryNameKeyMigrationNoOpWhenAlreadyMigrated(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := openLegacyProjectCategoryMigrationDB(t, dialect)
			require.NoError(t, db.Create(&legacyUnindexedProjectCategory{Name: "Tools", Enabled: true}).Error)
			require.NoError(t, migrateProjectCategoryNameKey(db))
			for range 2 {
				require.NoError(t, db.AutoMigrate(&ProjectCategory{}))
			}

			sqlCapture := &projectMigrationSQLLogger{}
			db.Logger = sqlCapture
			require.NoError(t, migrateProjectCategoryNameKey(db))
			for _, statement := range sqlCapture.statements {
				upper := strings.ToUpper(strings.TrimSpace(statement))
				for _, prefix := range []string{"ALTER ", "CREATE ", "DELETE ", "DROP ", "INSERT ", "UPDATE "} {
					assert.False(t, strings.HasPrefix(upper, prefix), statement)
				}
			}
		})
	}
}

func TestProjectCategoryNameKeyConflictMapping(t *testing.T) {
	assert.True(t, isProjectCategoryNameKeyConflict(gorm.ErrDuplicatedKey))
	assert.True(t, isProjectCategoryNameKeyConflict(&gomysql.MySQLError{Number: 1062}))
	assert.True(t, isProjectCategoryNameKeyConflict(&pgconn.PgError{Code: "23505"}))
	assert.False(t, isProjectCategoryNameKeyConflict(&gomysql.MySQLError{Number: 1064}))
	assert.False(t, isProjectCategoryNameKeyConflict(&pgconn.PgError{Code: "23503"}))
	assert.False(t, isProjectCategoryNameKeyConflict(assert.AnError))

	db, err := gorm.Open(sqlite.Open("file:sqlite_conflict_mapping?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	require.NoError(t, db.Exec("CREATE TABLE conflict_mapping (name TEXT UNIQUE)").Error)
	require.NoError(t, db.Exec("INSERT INTO conflict_mapping (name) VALUES ('Tools')").Error)
	sqliteConflict := db.Exec("INSERT INTO conflict_mapping (name) VALUES ('Tools')").Error
	require.Error(t, sqliteConflict)
	assert.True(t, isProjectCategoryNameKeyConflict(sqliteConflict))
}

func openLegacyProjectCategoryMigrationDB(t *testing.T, dialect string) *gorm.DB {
	t.Helper()
	db := openProjectTestDB(t, dialect)
	legacyUnindexedProjectCategoryTableName = db.NamingStrategy.TableName("ProjectCategory")
	legacyProjectTableName = db.NamingStrategy.TableName("Project")
	require.NoError(t, db.AutoMigrate(&legacyUnindexedProjectCategory{}, &legacyProject{}))
	return db
}

type projectMigrationSQLLogger struct {
	statements []string
}

func (logger *projectMigrationSQLLogger) LogMode(logger.LogLevel) logger.Interface {
	return logger
}

func (logger *projectMigrationSQLLogger) Info(context.Context, string, ...any) {}

func (logger *projectMigrationSQLLogger) Warn(context.Context, string, ...any) {}

func (logger *projectMigrationSQLLogger) Error(context.Context, string, ...any) {}

func (logger *projectMigrationSQLLogger) Trace(_ context.Context, _ time.Time, fc func() (string, int64), _ error) {
	statement, _ := fc()
	logger.statements = append(logger.statements, statement)
}

func TestProjectModelRelationsAndTimestamps(t *testing.T) {
	db := openProjectTestDB(t, "sqlite")
	migrateProjectTestModels(t, db)

	owner := User{Username: "powner", Password: "hash", DisplayName: "Owner", AffCode: "powner-aff"}
	memberUser := User{Username: "pmember", Password: "hash", DisplayName: "Member", AffCode: "pmember-aff"}
	require.NoError(t, db.Create(&owner).Error)
	require.NoError(t, db.Create(&memberUser).Error)

	category := ProjectCategory{Name: "AI Tools", Description: "Developer tools", SortOrder: 10, Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	require.Positive(t, category.CreatedAt)
	require.Positive(t, category.UpdatedAt)
	project := Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Project Atlas",
		Summary:           "A collaborative AI project",
		Description:       "# Project Atlas",
		PublicationStatus: ProjectPublicationStatusPublished,
		DevelopmentStatus: ProjectDevelopmentStatusDeveloping,
		TechStack:         `["Go","React"]`,
		Tags:              `["AI","developer-tools"]`,
	}
	require.NoError(t, db.Create(&project).Error)
	require.Positive(t, project.CreatedAt)
	require.Positive(t, project.UpdatedAt)

	member := ProjectMember{
		ProjectId: project.Id,
		UserId:    memberUser.Id,
		Name:      "Member",
		StudentId: "2401170103",
		Role:      "Maintainer",
	}
	image := ProjectImage{ProjectId: project.Id, Url: "/project-images/cover.webp", SortOrder: 0}
	like := ProjectLike{ProjectId: project.Id, UserId: owner.Id}
	require.NoError(t, db.Create(&member).Error)
	require.NoError(t, db.Create(&image).Error)
	require.NoError(t, db.Create(&like).Error)
	assert.Positive(t, member.CreatedAt)
	assert.Positive(t, member.UpdatedAt)
	assert.Positive(t, image.CreatedAt)
	assert.Positive(t, image.UpdatedAt)
	assert.Positive(t, like.CreatedAt)
	assert.Positive(t, like.UpdatedAt)

	var loaded Project
	require.NoError(t, db.
		Preload("Owner").
		Preload("Category").
		Preload("Members").
		Preload("Images").
		Preload("Likes").
		First(&loaded, project.Id).Error)
	assert.Equal(t, owner.Username, loaded.Owner.Username)
	assert.Equal(t, category.Name, loaded.Category.Name)
	require.Len(t, loaded.Members, 1)
	require.Len(t, loaded.Images, 1)
	require.Len(t, loaded.Likes, 1)
	assert.Equal(t, memberUser.Id, loaded.Members[0].UserId)
	assert.Equal(t, image.Url, loaded.Images[0].Url)
	assert.Equal(t, owner.Id, loaded.Likes[0].UserId)

	require.NoError(t, db.Model(&Project{}).Where("id = ?", project.Id).UpdateColumn("updated_at", 100).Error)
	require.NoError(t, db.Model(&Project{}).Where("id = ?", project.Id).Update("summary", "Updated summary").Error)
	var updated Project
	require.NoError(t, db.First(&updated, project.Id).Error)
	assert.Greater(t, updated.UpdatedAt, int64(100))

	require.NoError(t, db.Delete(&updated).Error)
	var deleted Project
	require.ErrorIs(t, db.First(&deleted, project.Id).Error, gorm.ErrRecordNotFound)
	require.NoError(t, db.Unscoped().First(&deleted, project.Id).Error)
	assert.True(t, deleted.DeletedAt.Valid)
}

func TestProjectModelIndexesAndUniqueLike(t *testing.T) {
	db := openProjectTestDB(t, "sqlite")
	migrateProjectTestModels(t, db)

	for _, indexName := range []string{
		"idx_projects_owner_id",
		"idx_projects_category_id",
		"idx_projects_publication_status",
		"idx_projects_development_status",
		"idx_projects_created_at",
	} {
		assert.True(t, db.Migrator().HasIndex(&Project{}, indexName), indexName)
	}
	require.True(t, db.Migrator().HasIndex(&ProjectCategory{}, "idx_project_categories_name_key"))
	require.True(t, db.Migrator().HasIndex(&ProjectLike{}, "idx_project_likes_project_user"))

	var columns []struct {
		Name string `gorm:"column:name"`
	}
	require.NoError(t, db.Raw("SELECT name FROM pragma_index_info(?) ORDER BY seqno", "idx_project_likes_project_user").Scan(&columns).Error)
	require.Len(t, columns, 2)
	assert.Equal(t, []string{"project_id", "user_id"}, []string{columns[0].Name, columns[1].Name})

	owner := User{Username: "pliker", Password: "hash", AffCode: "pliker-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := ProjectCategory{Name: "Likes", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := Project{OwnerId: owner.Id, CategoryId: category.Id, Title: "Like test", PublicationStatus: ProjectPublicationStatusPublished, DevelopmentStatus: ProjectDevelopmentStatusMaintained}
	require.NoError(t, db.Create(&project).Error)
	require.NoError(t, db.Create(&ProjectLike{ProjectId: project.Id, UserId: owner.Id}).Error)
	assert.Error(t, db.Create(&ProjectLike{ProjectId: project.Id, UserId: owner.Id}).Error)
}

func TestProjectImageUploadModelMetadataAndIndexes(t *testing.T) {
	db := openProjectTestDB(t, "sqlite")
	migrateProjectTestModels(t, db)

	upload := ProjectImageUpload{
		UploaderId: 7,
		Filename:   strings.Repeat("a", 32) + ".webp",
		Size:       1234,
		MimeType:   "image/webp",
		Width:      640,
		Height:     480,
		Status:     ProjectImageUploadStatusPending,
	}
	require.NoError(t, db.Create(&upload).Error)
	assert.Positive(t, upload.Id)
	assert.Positive(t, upload.CreatedAt)
	assert.Positive(t, upload.UpdatedAt)
	assert.True(t, db.Migrator().HasIndex(&ProjectImageUpload{}, "idx_project_image_uploads_filename"))
	assert.True(t, db.Migrator().HasIndex(&ProjectImageUpload{}, "idx_project_image_uploads_status"))

	duplicate := upload
	duplicate.Id = 0
	assert.Error(t, db.Create(&duplicate).Error)
}

func TestProjectImageUploadMigrationPreservesExistingProjectImages(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := openProjectTestDB(t, dialect)
			require.NoError(t, db.AutoMigrate(
				&User{},
				&ProjectCategory{},
				&Project{},
				&ProjectImage{},
			))
			owner := User{Username: "upload-migration-owner", Password: "hash", AffCode: "upload-migration-aff"}
			require.NoError(t, db.Create(&owner).Error)
			category := ProjectCategory{Name: "Upload Migration", Enabled: true}
			require.NoError(t, db.Create(&category).Error)
			project := Project{
				OwnerId: owner.Id, CategoryId: category.Id, Title: "Existing project",
				Summary: "Summary", Description: "Description",
				PublicationStatus: ProjectPublicationStatusDraft,
				DevelopmentStatus: ProjectDevelopmentStatusDeveloping,
			}
			require.NoError(t, db.Create(&project).Error)
			image := ProjectImage{ProjectId: project.Id, Url: "/api/project-images/" + strings.Repeat("a", 32) + ".png"}
			require.NoError(t, db.Create(&image).Error)

			for range 2 {
				require.NoError(t, db.AutoMigrate(&ProjectImageUpload{}))
			}

			var stored ProjectImage
			require.NoError(t, db.First(&stored, image.Id).Error)
			assert.Equal(t, image.Url, stored.Url)
			assert.True(t, db.Migrator().HasTable(&ProjectImageUpload{}))
			assert.True(t, db.Migrator().HasIndex(&ProjectImageUpload{}, "idx_project_image_uploads_filename"))
		})
	}
}

func TestProjectDatabaseMatrix(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := openProjectTestDB(t, dialect)
			migrateProjectTestModels(t, db)
			previousDB := DB
			DB = db
			t.Cleanup(func() { DB = previousDB })

			owner := User{Username: "matrixowner", Password: "hash", AffCode: "matrix-owner-aff"}
			require.NoError(t, db.Create(&owner).Error)
			category := ProjectCategory{Name: "Database Matrix", Enabled: true}
			require.NoError(t, CreateProjectCategory(&category))
			assert.Equal(t, ProjectCategoryNameKey("Database Matrix"), category.NameKey)
			duplicate := ProjectCategory{Name: " database   MATRIX ", Enabled: true}
			assert.ErrorIs(t, CreateProjectCategory(&duplicate), ErrProjectCategoryNameExists)
			project := Project{
				OwnerId:           owner.Id,
				CategoryId:        category.Id,
				Title:             "Matrix project",
				PublicationStatus: ProjectPublicationStatusDraft,
				DevelopmentStatus: ProjectDevelopmentStatusRecruiting,
			}
			require.NoError(t, db.Create(&project).Error)
			require.NoError(t, db.Create(&ProjectMember{ProjectId: project.Id, UserId: owner.Id, Name: "Owner", Role: "Lead"}).Error)
			require.NoError(t, db.Create(&ProjectImage{ProjectId: project.Id, Url: "/project-images/matrix.webp"}).Error)
			require.NoError(t, db.Create(&ProjectLike{ProjectId: project.Id, UserId: 7}).Error)
			assert.Error(t, db.Create(&ProjectLike{ProjectId: project.Id, UserId: 7}).Error)
			upload := ProjectImageUpload{
				UploaderId: owner.Id,
				Filename:   strings.Repeat("e", 32) + ".png",
				Size:       3,
				MimeType:   "image/png",
				Width:      2,
				Height:     2,
				Status:     ProjectImageUploadStatusPending,
			}
			require.NoError(t, db.Create(&upload).Error)

			var loaded Project
			require.NoError(t, db.
				Preload("Category").
				Preload("Members").
				Preload("Images").
				Preload("Likes").
				First(&loaded, project.Id).Error)
			assert.Equal(t, category.Id, loaded.CategoryId)
			assert.Len(t, loaded.Members, 1)
			assert.Len(t, loaded.Images, 1)
			assert.Len(t, loaded.Likes, 1)
			assert.Positive(t, loaded.CreatedAt)
			assert.Positive(t, loaded.UpdatedAt)
			var storedUpload ProjectImageUpload
			require.NoError(t, db.First(&storedUpload, upload.Id).Error)
			assert.Equal(t, ProjectImageUploadStatusPending, storedUpload.Status)
		})
	}
}

func openProjectTestDB(t *testing.T, dialect string) *gorm.DB {
	t.Helper()

	var driver gorm.Dialector
	switch dialect {
	case "sqlite":
		driver = sqlite.Open(fmt.Sprintf("file:project_models_%d?mode=memory&cache=shared", time.Now().UnixNano()))
	case "mysql":
		dsn := strings.TrimSpace(os.Getenv("TEST_MYSQL_DSN"))
		if dsn == "" {
			t.Skip("TEST_MYSQL_DSN is not configured")
		}
		driver = mysql.Open(dsn)
	case "postgres":
		dsn := strings.TrimSpace(os.Getenv("TEST_POSTGRES_DSN"))
		if dsn == "" {
			t.Skip("TEST_POSTGRES_DSN is not configured")
		}
		_, dsn = prepareProjectPostgresSchema(t, dsn)
		driver = postgres.Open(dsn)
	default:
		t.Fatalf("unsupported dialect %q", dialect)
	}

	prefix := fmt.Sprintf("project_test_%d_", time.Now().UnixNano())
	db, err := gorm.Open(driver, &gorm.Config{
		NamingStrategy: schema.NamingStrategy{TablePrefix: prefix},
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	versionSQL := "SELECT version()"
	if dialect == "sqlite" {
		versionSQL = "SELECT sqlite_version()"
	}
	var version string
	require.NoError(t, db.Raw(versionSQL).Scan(&version).Error)
	t.Logf("database version: %s", version)

	t.Cleanup(func() {
		require.NoError(t, db.Migrator().DropTable(
			&ProjectLike{},
			&ProjectImage{},
			&ProjectImageUpload{},
			&ProjectMember{},
			&Project{},
			&ProjectCategory{},
			&User{},
		))
		require.NoError(t, sqlDB.Close())
	})
	return db
}

func prepareProjectPostgresSchema(t *testing.T, dsn string) (string, string) {
	t.Helper()
	schemaName := fmt.Sprintf("project_test_%d_%d", os.Getpid(), time.Now().UnixNano())
	adminDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, adminDB.Exec(`CREATE SCHEMA "`+schemaName+`"`).Error)
	adminSQLDB, err := adminDB.DB()
	require.NoError(t, err)
	require.NoError(t, adminSQLDB.Close())
	t.Cleanup(func() {
		cleanupDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
		require.NoError(t, err)
		require.NoError(t, cleanupDB.Exec(`DROP SCHEMA IF EXISTS "`+schemaName+`" CASCADE`).Error)
		cleanupSQLDB, err := cleanupDB.DB()
		require.NoError(t, err)
		require.NoError(t, cleanupSQLDB.Close())
	})

	parsed, err := url.Parse(dsn)
	require.NoError(t, err)
	query := parsed.Query()
	query.Set("search_path", schemaName)
	parsed.RawQuery = query.Encode()
	return schemaName, parsed.String()
}

func migrateProjectTestModels(t *testing.T, db *gorm.DB) {
	t.Helper()
	for range 2 {
		require.NoError(t, db.AutoMigrate(
			&User{},
			&ProjectCategory{},
			&Project{},
			&ProjectMember{},
			&ProjectImage{},
			&ProjectImageUpload{},
			&ProjectLike{},
		))
	}
}
