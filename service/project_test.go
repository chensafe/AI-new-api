package service

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type projectMutationServiceFixture struct {
	owner    model.User
	other    model.User
	admin    model.User
	category model.ProjectCategory
}

func useProjectMutationServiceTestDB(t *testing.T) *gorm.DB {
	return useProjectMutationServiceTestDBDialect(t, "sqlite", "")
}

func useProjectMutationServiceTestDBDialect(t *testing.T, dialect, dsn string) *gorm.DB {
	t.Helper()
	var driver gorm.Dialector
	switch dialect {
	case "sqlite":
		dsn = fmt.Sprintf("file:project_mutation_service_%d?mode=memory&cache=shared", time.Now().UnixNano())
		driver = sqlite.Open(dsn)
	case "mysql":
		driver = gormmysql.Open(dsn)
	case "postgres":
		driver = postgres.Open(dsn)
	default:
		t.Fatalf("unsupported dialect %q", dialect)
	}
	prefix := fmt.Sprintf("project_mutation_%d_", time.Now().UnixNano())
	db, err := gorm.Open(driver, &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Silent),
		NamingStrategy: schema.NamingStrategy{TablePrefix: prefix},
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	previous := model.DB
	model.DB = db
	t.Cleanup(func() {
		model.DB = previous
		require.NoError(t, db.Migrator().DropTable(
			&model.ProjectImage{},
			&model.ProjectMember{},
			&model.Project{},
			&model.ProjectCategory{},
			&model.User{},
		))
		require.NoError(t, sqlDB.Close())
	})
	require.NoError(t, db.AutoMigrate(
		&model.User{},
		&model.ProjectCategory{},
		&model.Project{},
		&model.ProjectMember{},
		&model.ProjectImage{},
	))
	return db
}

func seedProjectMutationServiceFixture(t *testing.T, db *gorm.DB) projectMutationServiceFixture {
	t.Helper()
	fixture := projectMutationServiceFixture{
		owner: model.User{
			Username:    "project-owner",
			Password:    "unused",
			DisplayName: "Project Owner",
			StudentId:   "24010001",
			AffCode:     "project-owner-aff",
		},
		other: model.User{
			Username:    "other-user",
			Password:    "unused",
			DisplayName: "Other User",
			StudentId:   "24010002",
			AffCode:     "other-user-aff",
		},
		admin: model.User{
			Username:    "project-admin",
			Password:    "unused",
			DisplayName: "Project Admin",
			AffCode:     "project-admin-aff",
			Role:        common.RoleAdminUser,
		},
		category: model.ProjectCategory{Name: "Developer Tools", Enabled: true},
	}
	require.NoError(t, db.Create(&fixture.owner).Error)
	require.NoError(t, db.Create(&fixture.other).Error)
	require.NoError(t, db.Create(&fixture.admin).Error)
	require.NoError(t, db.Create(&fixture.category).Error)
	return fixture
}

func validProjectMutationInput(categoryID int) ProjectMutationInput {
	return ProjectMutationInput{
		CategoryId:        categoryID,
		Title:             "Project Toolkit",
		Summary:           "A useful project toolkit",
		Description:       "## Overview\n\nProject details.",
		CoverImageUrl:     "/api/project-images/cover.png",
		RepositoryUrl:     "https://example.com/repository",
		DemoUrl:           "https://example.com/demo",
		DocsUrl:           "https://example.com/docs",
		ContactUrl:        "https://example.com/contact",
		TechStack:         []string{"Go", "React"},
		Tags:              []string{"developer-tools", "ai"},
		RecruitingRoles:   []string{"Backend maintainer"},
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusRecruiting,
		Members: []ProjectMemberInput{
			{
				UserId:     0,
				Name:       "External Member",
				StudentId:  "external-1",
				Role:       "Frontend maintainer",
				AvatarUrl:  "/api/project-images/avatar.png",
				ProfileUrl: "https://example.com/profile",
				SortOrder:  1,
			},
		},
		Images: []ProjectImageInput{
			{Url: "/api/project-images/screenshot.png", SortOrder: 1},
		},
	}
}

func fullProjectUpdateInput(input ProjectMutationInput) ProjectUpdateInput {
	return ProjectUpdateInput{
		CategoryId:        &input.CategoryId,
		Title:             &input.Title,
		Summary:           &input.Summary,
		Description:       &input.Description,
		CoverImageUrl:     &input.CoverImageUrl,
		RepositoryUrl:     &input.RepositoryUrl,
		DemoUrl:           &input.DemoUrl,
		DocsUrl:           &input.DocsUrl,
		ContactUrl:        &input.ContactUrl,
		TechStack:         &input.TechStack,
		Tags:              &input.Tags,
		RecruitingRoles:   &input.RecruitingRoles,
		PublicationStatus: &input.PublicationStatus,
		DevelopmentStatus: &input.DevelopmentStatus,
		Members:           &input.Members,
		Images:            &input.Images,
	}
}

func TestProjectCRUDCreateAndReplaceRelations(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	input := validProjectMutationInput(fixture.category.Id)
	input.Members = []ProjectMemberInput{{
		UserId: fixture.owner.Id,
		Role:   "Owner",
	}}

	project, err := CreateProject(fixture.owner.Id, input)
	require.NoError(t, err)
	require.NotZero(t, project.Id)
	assert.Equal(t, fixture.owner.Id, project.OwnerId)
	assert.Equal(t, "Go, React", project.TechStack)
	assert.Equal(t, "developer-tools, ai", project.Tags)
	assert.Contains(t, project.SearchText, "project toolkit")
	assert.NotEmpty(t, project.TechStackKey)
	require.Len(t, project.Members, 1)
	assert.Equal(t, "Project Owner", project.Members[0].Name)
	assert.Equal(t, "24010001", project.Members[0].StudentId)
	require.Len(t, project.Images, 1)

	update := validProjectMutationInput(fixture.category.Id)
	update.Title = "Updated Rust Toolkit"
	update.TechStack = []string{"Rust", "React"}
	update.Tags = []string{"systems", "tools"}
	update.PublicationStatus = model.ProjectPublicationStatusUnlisted
	update.Members = []ProjectMemberInput{
		{Name: "Maintainer One", Role: "Backend", SortOrder: 2},
		{Name: "Maintainer Two", Role: "Frontend", SortOrder: 1},
	}
	update.Images = []ProjectImageInput{
		{Url: "/api/project-images/new-one.png", SortOrder: 1},
		{Url: "/api/project-images/new-two.png", SortOrder: 2},
	}

	updated, err := UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, fullProjectUpdateInput(update))
	require.NoError(t, err)
	assert.Equal(t, "Updated Rust Toolkit", updated.Title)
	assert.Equal(t, "Rust, React", updated.TechStack)
	assert.Equal(t, model.ProjectPublicationStatusUnlisted, updated.PublicationStatus)
	assert.Contains(t, updated.SearchText, "updated rust toolkit")
	require.Len(t, updated.Members, 2)
	require.Len(t, updated.Images, 2)

	var oldMemberCount int64
	require.NoError(t, db.Unscoped().Model(&model.ProjectMember{}).
		Where("project_id = ? AND name = ?", project.Id, "Project Owner").
		Count(&oldMemberCount).Error)
	assert.Zero(t, oldMemberCount)
	var oldImageCount int64
	require.NoError(t, db.Unscoped().Model(&model.ProjectImage{}).
		Where("project_id = ? AND url = ?", project.Id, "/api/project-images/screenshot.png").
		Count(&oldImageCount).Error)
	assert.Zero(t, oldImageCount)
}

func TestProjectMutationValidation(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)

	for _, tc := range []struct {
		name   string
		mutate func(*ProjectMutationInput)
		want   error
	}{
		{
			name: "title required",
			mutate: func(input *ProjectMutationInput) {
				input.Title = " "
			},
			want: ErrProjectTitleRequired,
		},
		{
			name: "title too long",
			mutate: func(input *ProjectMutationInput) {
				input.Title = strings.Repeat("a", projectTitleMaxRunes+1)
			},
			want: ErrProjectTitleTooLong,
		},
		{
			name: "summary too long",
			mutate: func(input *ProjectMutationInput) {
				input.Summary = strings.Repeat("a", projectSummaryMaxRunes+1)
			},
			want: ErrProjectSummaryTooLong,
		},
		{
			name: "repository must use http",
			mutate: func(input *ProjectMutationInput) {
				input.RepositoryUrl = "ftp://example.com/repository"
			},
			want: ErrProjectInvalidURL,
		},
		{
			name: "demo must use https",
			mutate: func(input *ProjectMutationInput) {
				input.DemoUrl = "javascript:alert(1)"
			},
			want: ErrProjectInvalidURL,
		},
		{
			name: "docs relative url rejected",
			mutate: func(input *ProjectMutationInput) {
				input.DocsUrl = "/docs"
			},
			want: ErrProjectInvalidURL,
		},
		{
			name: "contact missing host",
			mutate: func(input *ProjectMutationInput) {
				input.ContactUrl = "https://"
			},
			want: ErrProjectInvalidURL,
		},
		{
			name: "invalid publication status",
			mutate: func(input *ProjectMutationInput) {
				input.PublicationStatus = "pending"
			},
			want: ErrProjectInvalidPublicationStatus,
		},
		{
			name: "invalid development status",
			mutate: func(input *ProjectMutationInput) {
				input.DevelopmentStatus = "unknown"
			},
			want: ErrProjectInvalidDevelopmentStatus,
		},
		{
			name: "member name required",
			mutate: func(input *ProjectMutationInput) {
				input.Members = []ProjectMemberInput{{Role: "Maintainer"}}
			},
			want: ErrProjectMemberNameRequired,
		},
		{
			name: "member profile must use http",
			mutate: func(input *ProjectMutationInput) {
				input.Members = []ProjectMemberInput{{
					Name:       "Member",
					Role:       "Maintainer",
					ProfileUrl: "mailto:member@example.com",
				}}
			},
			want: ErrProjectInvalidURL,
		},
		{
			name: "image url required",
			mutate: func(input *ProjectMutationInput) {
				input.Images = []ProjectImageInput{{}}
			},
			want: ErrProjectImageURLRequired,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := validProjectMutationInput(fixture.category.Id)
			tc.mutate(&input)
			_, err := CreateProject(fixture.owner.Id, input)
			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestProjectCRUDCategoryAvailability(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	disabled := model.ProjectCategory{Name: "Disabled", Enabled: false}
	require.NoError(t, db.Create(&disabled).Error)

	input := validProjectMutationInput(disabled.Id)
	_, err := CreateProject(fixture.owner.Id, input)
	assert.ErrorIs(t, err, ErrProjectCategoryUnavailable)

	project := model.Project{
		OwnerId:           fixture.owner.Id,
		CategoryId:        disabled.Id,
		Title:             "Existing Disabled Category",
		Summary:           "Existing summary",
		Description:       "Existing description",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&project).Error)
	preserve := validProjectMutationInput(disabled.Id)
	preserve.Title = "Preserved Disabled Category"
	preserve.PublicationStatus = model.ProjectPublicationStatusDraft
	preserve.DevelopmentStatus = model.ProjectDevelopmentStatusDeveloping
	updated, err := UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, fullProjectUpdateInput(preserve))
	require.NoError(t, err)
	assert.Equal(t, disabled.Id, updated.CategoryId)

	enabled := model.ProjectCategory{Name: "Enabled", Enabled: true}
	require.NoError(t, db.Create(&enabled).Error)
	move := validProjectMutationInput(enabled.Id)
	move.CategoryId = enabled.Id
	_, err = UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, fullProjectUpdateInput(move))
	require.NoError(t, err)

	_, err = UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, fullProjectUpdateInput(validProjectMutationInput(disabled.Id)))
	assert.ErrorIs(t, err, ErrProjectCategoryUnavailable)
}

func TestProjectMutationUpdateRejectsNonPositiveCategoryID(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project, err := CreateProject(fixture.owner.Id, validProjectMutationInput(fixture.category.Id))
	require.NoError(t, err)

	for _, categoryID := range []int{0, -1} {
		t.Run(strconv.Itoa(categoryID), func(t *testing.T) {
			_, err := UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, ProjectUpdateInput{
				CategoryId: &categoryID,
			})
			assert.ErrorIs(t, err, ErrProjectCategoryInvalidID)
		})
	}
}

func TestProjectMutationOwnershipAndAdminOverride(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project, err := CreateProject(fixture.owner.Id, validProjectMutationInput(fixture.category.Id))
	require.NoError(t, err)

	_, err = UpdateProject(project.Id, fixture.other.Id, common.RoleCommonUser, fullProjectUpdateInput(validProjectMutationInput(fixture.category.Id)))
	assert.ErrorIs(t, err, ErrProjectForbidden)
	assert.ErrorIs(t, DeleteProject(project.Id, fixture.other.Id, common.RoleCommonUser), ErrProjectForbidden)

	adminUpdate := validProjectMutationInput(fixture.category.Id)
	adminUpdate.Title = "Admin Updated"
	updated, err := UpdateProject(project.Id, fixture.admin.Id, common.RoleAdminUser, fullProjectUpdateInput(adminUpdate))
	require.NoError(t, err)
	assert.Equal(t, fixture.owner.Id, updated.OwnerId)
	assert.Equal(t, "Admin Updated", updated.Title)

	ownerUpdate := validProjectMutationInput(fixture.category.Id)
	ownerUpdate.Title = "Owner Updated"
	_, err = UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, fullProjectUpdateInput(ownerUpdate))
	require.NoError(t, err)
	require.NoError(t, DeleteProject(project.Id, fixture.admin.Id, common.RoleAdminUser))
	assert.ErrorIs(t, db.First(&model.Project{}, project.Id).Error, gorm.ErrRecordNotFound)
}

func TestProjectMutationStatusOnlyUpdatePreservesFields(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project, err := CreateProject(fixture.owner.Id, validProjectMutationInput(fixture.category.Id))
	require.NoError(t, err)

	status := model.ProjectPublicationStatusUnlisted
	updated, err := UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, ProjectUpdateInput{
		PublicationStatus: &status,
	})
	require.NoError(t, err)
	assert.Equal(t, model.ProjectPublicationStatusUnlisted, updated.PublicationStatus)
	assert.Equal(t, project.Title, updated.Title)
	assert.Equal(t, project.Summary, updated.Summary)
	assert.Equal(t, project.Description, updated.Description)
	assert.Equal(t, project.RepositoryUrl, updated.RepositoryUrl)
	require.Len(t, updated.Members, len(project.Members))
	require.Len(t, updated.Images, len(project.Images))
}

func TestProjectMutationRollbackOnRelationFailure(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	callbackName := "fail_project_image_create"
	require.NoError(t, db.Callback().Create().Before("gorm:create").Register(callbackName, func(tx *gorm.DB) {
		if strings.HasSuffix(tx.Statement.Table, "project_images") {
			tx.AddError(errors.New("forced image relation failure"))
		}
	}))
	t.Cleanup(func() {
		require.NoError(t, db.Callback().Create().Remove(callbackName))
	})

	_, err := CreateProject(fixture.owner.Id, validProjectMutationInput(fixture.category.Id))
	require.Error(t, err)
	var projectCount int64
	require.NoError(t, db.Model(&model.Project{}).Count(&projectCount).Error)
	assert.Zero(t, projectCount)
	var memberCount int64
	require.NoError(t, db.Model(&model.ProjectMember{}).Count(&memberCount).Error)
	assert.Zero(t, memberCount)

	require.NoError(t, db.Callback().Create().Remove(callbackName))
	project, err := CreateProject(fixture.owner.Id, validProjectMutationInput(fixture.category.Id))
	require.NoError(t, err)
	require.NoError(t, db.Callback().Create().Before("gorm:create").Register(callbackName, func(tx *gorm.DB) {
		if strings.HasSuffix(tx.Statement.Table, "project_images") {
			tx.AddError(errors.New("forced image relation failure"))
		}
	}))

	update := validProjectMutationInput(fixture.category.Id)
	update.Title = "Must Roll Back"
	update.Members = []ProjectMemberInput{{Name: "New Member", Role: "New Role"}}
	update.Images = []ProjectImageInput{{Url: "/api/project-images/rollback.png"}}
	_, err = UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, fullProjectUpdateInput(update))
	require.Error(t, err)

	var stored model.Project
	require.NoError(t, db.First(&stored, project.Id).Error)
	assert.Equal(t, project.Title, stored.Title)
	assert.Contains(t, stored.SearchText, "project toolkit")
	var storedMembers []model.ProjectMember
	require.NoError(t, db.Where("project_id = ?", project.Id).Find(&storedMembers).Error)
	require.Len(t, storedMembers, 1)
	assert.Equal(t, "External Member", storedMembers[0].Name)
	var storedImages []model.ProjectImage
	require.NoError(t, db.Where("project_id = ?", project.Id).Find(&storedImages).Error)
	require.Len(t, storedImages, 1)
	assert.Equal(t, "/api/project-images/screenshot.png", storedImages[0].Url)
}

func TestProjectCRUDPropagatesModelBudgetErrors(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	input := validProjectMutationInput(fixture.category.Id)
	input.Description = strings.Repeat("a", model.ProjectDescriptionMaxBytes+1)

	_, err := CreateProject(fixture.owner.Id, input)
	assert.ErrorIs(t, err, model.ErrProjectDescriptionTooLong)
}

func TestProjectCRUDDatabaseMatrix(t *testing.T) {
	for _, tc := range []struct {
		dialect string
		env     string
	}{
		{dialect: "sqlite"},
		{dialect: "mysql", env: "TEST_MYSQL_DSN"},
		{dialect: "postgres", env: "TEST_POSTGRES_DSN"},
	} {
		t.Run(tc.dialect, func(t *testing.T) {
			dsn := ""
			if tc.env != "" {
				dsn = strings.TrimSpace(os.Getenv(tc.env))
				if dsn == "" {
					t.Skip(tc.env + " is not configured")
				}
			}
			db := useProjectMutationServiceTestDBDialect(t, tc.dialect, dsn)
			fixture := seedProjectMutationServiceFixture(t, db)

			project, err := CreateProject(fixture.owner.Id, validProjectMutationInput(fixture.category.Id))
			require.NoError(t, err)
			assert.NotEmpty(t, project.SearchText)
			assert.NotEmpty(t, project.TechStackKey)

			status := model.ProjectPublicationStatusUnlisted
			title := "Matrix Updated"
			members := []ProjectMemberInput{{Name: "Matrix Member", Role: "Maintainer"}}
			images := []ProjectImageInput{{Url: "/api/project-images/matrix.png"}}
			updated, err := UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, ProjectUpdateInput{
				Title:             &title,
				PublicationStatus: &status,
				Members:           &members,
				Images:            &images,
			})
			require.NoError(t, err)
			assert.Equal(t, "Matrix Updated", updated.Title)
			assert.Equal(t, model.ProjectPublicationStatusUnlisted, updated.PublicationStatus)
			require.Len(t, updated.Members, 1)
			require.Len(t, updated.Images, 1)
			assert.Contains(t, updated.SearchText, "matrix updated")
		})
	}
}
