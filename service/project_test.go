package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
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
		dsn = filepath.Join(t.TempDir(), "project-mutation-service.db") +
			"?_pragma=busy_timeout(30000)&_pragma=journal_mode(WAL)&_txlock=immediate"
		driver = sqlite.Open(dsn)
	case "mysql":
		driver = gormmysql.Open(dsn)
	case "postgres":
		_, dsn = prepareProjectMutationPostgresSchema(t, dsn)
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
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(10)

	previous := model.DB
	previousMain, previousLog := common.MainDatabaseType(), common.LogDatabaseType()
	model.DB = db
	databaseType := common.DatabaseType(dialect)
	if dialect == "sqlite" {
		databaseType = common.DatabaseTypeSQLite
	}
	common.SetDatabaseTypes(databaseType, databaseType)
	t.Cleanup(func() {
		model.DB = previous
		common.SetDatabaseTypes(previousMain, previousLog)
		require.NoError(t, db.Migrator().DropTable(
			&model.ProjectLike{},
			&model.ProjectImage{},
			&model.ProjectImageUpload{},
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
		&model.ProjectImageUpload{},
		&model.ProjectLike{},
	))
	return db
}

func prepareProjectMutationPostgresSchema(t *testing.T, dsn string) (string, string) {
	t.Helper()
	schemaName := fmt.Sprintf("project_mutation_%d_%d", os.Getpid(), time.Now().UnixNano())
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

func TestProjectMutationLinkedMemberRules(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)

	otherLink := validProjectMutationInput(fixture.category.Id)
	otherLink.Members = []ProjectMemberInput{{
		UserId: fixture.other.Id,
		Name:   "Forged User",
		Role:   "Maintainer",
	}}
	project, err := CreateProject(fixture.owner.Id, otherLink)
	require.NoError(t, err)
	require.Len(t, project.Members, 1)
	assert.Zero(t, project.Members[0].UserId)
	assert.Equal(t, model.ProjectMemberStatusAccepted, project.Members[0].Status)
	assert.Equal(t, "Forged User", project.Members[0].Name)

	negativeLink := validProjectMutationInput(fixture.category.Id)
	negativeLink.Members = []ProjectMemberInput{{
		UserId: -1,
		Name:   "External Member",
		Role:   "Maintainer",
	}}
	_, err = CreateProject(fixture.owner.Id, negativeLink)
	assert.ErrorIs(t, err, ErrProjectMemberLinkedUserForbidden)

	selfLink := validProjectMutationInput(fixture.category.Id)
	selfLink.Members = []ProjectMemberInput{{
		UserId:    fixture.owner.Id,
		Name:      "Impersonated Name",
		StudentId: "impersonated-student",
		Role:      "Owner",
	}}
	selfProject, err := CreateProject(fixture.owner.Id, selfLink)
	require.NoError(t, err)
	require.Len(t, selfProject.Members, 1)
	assert.Equal(t, fixture.owner.DisplayName, selfProject.Members[0].Name)
	assert.Equal(t, fixture.owner.StudentId, selfProject.Members[0].StudentId)

	otherMembers := []ProjectMemberInput{{
		UserId: fixture.other.Id,
		Name:   "Forged Again",
		Role:   "Maintainer",
	}}
	updated, err := UpdateProject(selfProject.Id, fixture.owner.Id, common.RoleCommonUser, ProjectUpdateInput{
		Members: &otherMembers,
	})
	require.NoError(t, err)
	require.Len(t, updated.Members, 1)
	assert.Zero(t, updated.Members[0].UserId)
	assert.Equal(t, "Forged Again", updated.Members[0].Name)
}

func TestProjectMutationStudentIDInvitationLifecycle(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)

	input := validProjectMutationInput(fixture.category.Id)
	input.Members = []ProjectMemberInput{{
		Name:      "Ignored Name",
		StudentId: fixture.other.StudentId,
		Role:      "Maintainer",
	}}

	project, err := CreateProject(fixture.owner.Id, input)
	require.NoError(t, err)
	require.Len(t, project.Members, 1)
	assert.Equal(t, fixture.other.Id, project.Members[0].UserId)
	assert.Equal(t, fixture.other.DisplayName, project.Members[0].Name)
	assert.Equal(t, fixture.other.StudentId, project.Members[0].StudentId)
	assert.Equal(t, model.ProjectMemberStatusPending, project.Members[0].Status)

	publicProject, err := model.GetPublishedProject(project.Id)
	require.NoError(t, err)
	assert.Empty(t, publicProject.Members)

	invitations, err := ListProjectInvitations(fixture.other.Id)
	require.NoError(t, err)
	require.Len(t, invitations, 1)
	assert.Equal(t, project.Id, invitations[0].ProjectId)
	assert.Equal(t, fixture.owner.DisplayName, invitations[0].OwnerName)

	require.NoError(t, AcceptProjectInvitation(invitations[0].Id, fixture.other.Id))
	assert.ErrorIs(
		t,
		AcceptProjectInvitation(invitations[0].Id, fixture.other.Id),
		ErrProjectInvitationNotPending,
	)
	assert.Empty(t, mustListProjectInvitations(t, fixture.other.Id))

	publicProject, err = model.GetPublishedProject(project.Id)
	require.NoError(t, err)
	require.Len(t, publicProject.Members, 1)
	assert.Equal(t, fixture.other.DisplayName, publicProject.Members[0].Name)

	update := validProjectMutationInput(fixture.category.Id)
	update.Members = []ProjectMemberInput{{
		UserId:    fixture.other.Id,
		StudentId: fixture.other.StudentId,
		Role:      "Core maintainer",
	}}
	updated, err := UpdateProject(
		project.Id,
		fixture.owner.Id,
		common.RoleCommonUser,
		fullProjectUpdateInput(update),
	)
	require.NoError(t, err)
	require.Len(t, updated.Members, 1)
	assert.Equal(t, model.ProjectMemberStatusAccepted, updated.Members[0].Status)
	assert.Equal(t, "Core maintainer", updated.Members[0].Role)
}

func TestProjectMutationDeclineInvitationRemovesMember(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)

	input := validProjectMutationInput(fixture.category.Id)
	input.Members = []ProjectMemberInput{{
		Name:      fixture.other.DisplayName,
		StudentId: fixture.other.StudentId,
		Role:      "Maintainer",
	}}
	project, err := CreateProject(fixture.owner.Id, input)
	require.NoError(t, err)
	invitations := mustListProjectInvitations(t, fixture.other.Id)
	require.Len(t, invitations, 1)

	require.NoError(t, DeclineProjectInvitation(invitations[0].Id, fixture.other.Id))
	assert.Empty(t, mustListProjectInvitations(t, fixture.other.Id))

	publicProject, err := model.GetPublishedProject(project.Id)
	require.NoError(t, err)
	assert.Empty(t, publicProject.Members)
}

func mustListProjectInvitations(t *testing.T, userID int) []model.ProjectInvitation {
	t.Helper()
	invitations, err := ListProjectInvitations(userID)
	require.NoError(t, err)
	return invitations
}

func TestProjectMutationLinkedMemberUsesUsernameAsStudentIDFallback(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	require.NoError(t, db.Model(&model.User{}).
		Where("id = ?", fixture.owner.Id).
		Update("student_id", "").Error)

	input := validProjectMutationInput(fixture.category.Id)
	input.Members = []ProjectMemberInput{{
		UserId: fixture.owner.Id,
		Role:   "Owner",
	}}

	project, err := CreateProject(fixture.owner.Id, input)
	require.NoError(t, err)
	require.Len(t, project.Members, 1)
	assert.Equal(t, fixture.owner.Username, project.Members[0].StudentId)
}

func TestProjectMutationLinkedUsersLoadedOnce(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	var userQueries atomic.Int32
	callbackName := "count_project_linked_user_queries"
	require.NoError(t, db.Callback().Query().After("gorm:query").Register(callbackName, func(tx *gorm.DB) {
		if strings.HasSuffix(tx.Statement.Table, "users") {
			userQueries.Add(1)
		}
	}))
	t.Cleanup(func() {
		require.NoError(t, db.Callback().Query().Remove(callbackName))
	})

	input := validProjectMutationInput(fixture.category.Id)
	input.Members = make([]ProjectMemberInput, 5)
	for i := range input.Members {
		input.Members[i] = ProjectMemberInput{UserId: fixture.owner.Id, Role: "Maintainer"}
	}
	_, err := CreateProject(fixture.owner.Id, input)
	require.NoError(t, err)
	// One batch loads linked members and one preload loads the sanitized owner.
	assert.EqualValues(t, 2, userQueries.Load())
}

func TestProjectMutationRelationBounds(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)

	tooManyMembers := validProjectMutationInput(fixture.category.Id)
	tooManyMembers.Members = make([]ProjectMemberInput, 21)
	for i := range tooManyMembers.Members {
		tooManyMembers.Members[i] = ProjectMemberInput{Name: "Member", Role: "Maintainer"}
	}
	_, err := CreateProject(fixture.owner.Id, tooManyMembers)
	assert.ErrorIs(t, err, ErrProjectTooManyMembers)

	tooManyImages := validProjectMutationInput(fixture.category.Id)
	tooManyImages.Images = make([]ProjectImageInput, 9)
	for i := range tooManyImages.Images {
		tooManyImages.Images[i] = ProjectImageInput{Url: "/api/project-images/" + strconv.Itoa(i) + ".png"}
	}
	_, err = CreateProject(fixture.owner.Id, tooManyImages)
	assert.ErrorIs(t, err, ErrProjectTooManyImages)
}

func TestProjectMutationListEntriesRejectCommas(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)

	for _, tc := range []struct {
		name   string
		mutate func(*ProjectMutationInput)
	}{
		{name: "technology", mutate: func(input *ProjectMutationInput) {
			input.TechStack = []string{"Go,React"}
		}},
		{name: "tags", mutate: func(input *ProjectMutationInput) {
			input.Tags = []string{"tools,ai"}
		}},
		{name: "recruiting roles", mutate: func(input *ProjectMutationInput) {
			input.RecruitingRoles = []string{"Backend,Frontend"}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := validProjectMutationInput(fixture.category.Id)
			tc.mutate(&input)
			_, err := CreateProject(fixture.owner.Id, input)
			assert.ErrorIs(t, err, ErrProjectListEntryContainsComma)
		})
	}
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

func TestProjectMutationCreateRejectsNonPositiveCategoryID(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)

	for _, categoryID := range []int{0, -1} {
		t.Run(strconv.Itoa(categoryID), func(t *testing.T) {
			_, err := CreateProject(fixture.owner.Id, validProjectMutationInput(categoryID))
			assert.ErrorIs(t, err, ErrProjectCategoryInvalidID)
		})
	}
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
	_, err = DeleteProject(project.Id, fixture.other.Id, common.RoleCommonUser)
	assert.ErrorIs(t, err, ErrProjectForbidden)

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
	_, err = DeleteProject(project.Id, fixture.admin.Id, common.RoleAdminUser)
	require.NoError(t, err)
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

func TestProjectMutationPatchPreservesRelationIDs(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project, err := CreateProject(fixture.owner.Id, validProjectMutationInput(fixture.category.Id))
	require.NoError(t, err)
	require.Len(t, project.Members, 1)
	require.Len(t, project.Images, 1)
	memberID := project.Members[0].Id
	imageID := project.Images[0].Id

	title := "Title Only Update"
	updated, err := UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, ProjectUpdateInput{
		Title: &title,
	})
	require.NoError(t, err)
	require.Len(t, updated.Members, 1)
	require.Len(t, updated.Images, 1)
	assert.Equal(t, memberID, updated.Members[0].Id)
	assert.Equal(t, imageID, updated.Images[0].Id)
}

func TestProjectDeleteRemovesLikes(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	project, err := CreateProject(fixture.owner.Id, validProjectMutationInput(fixture.category.Id))
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.ProjectLike{ProjectId: project.Id, UserId: fixture.other.Id}).Error)

	_, err = DeleteProject(project.Id, fixture.owner.Id, common.RoleCommonUser)
	require.NoError(t, err)
	var likeCount int64
	require.NoError(t, db.Unscoped().Model(&model.ProjectLike{}).
		Where("project_id = ?", project.Id).
		Count(&likeCount).Error)
	assert.Zero(t, likeCount)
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

func TestProjectImageLifecycleTracksAndRemovesUploads(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	directory := t.TempDir()
	t.Setenv("PROJECT_IMAGE_DIR", directory)

	oldFilename := strings.Repeat("a", 32) + ".png"
	newFilename := strings.Repeat("b", 32) + ".png"
	require.NoError(t, os.WriteFile(filepath.Join(directory, oldFilename), []byte("old"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, newFilename), []byte("new"), 0o600))
	uploads := []model.ProjectImageUpload{
		{
			UploaderId: fixture.owner.Id,
			Filename:   oldFilename,
			Size:       3,
			MimeType:   "image/png",
			Width:      2,
			Height:     2,
			Status:     model.ProjectImageUploadStatusPending,
		},
		{
			UploaderId: fixture.owner.Id,
			Filename:   newFilename,
			Size:       3,
			MimeType:   "image/png",
			Width:      2,
			Height:     2,
			Status:     model.ProjectImageUploadStatusPending,
		},
	}
	require.NoError(t, db.Create(&uploads).Error)

	input := validProjectMutationInput(fixture.category.Id)
	input.Images = []ProjectImageInput{{Url: "/api/project-images/" + oldFilename}}
	project, err := CreateProject(fixture.owner.Id, input)
	require.NoError(t, err)
	var storedOldUpload model.ProjectImageUpload
	require.NoError(t, db.First(&storedOldUpload, uploads[0].Id).Error)
	assert.Equal(t, model.ProjectImageUploadStatusAttached, storedOldUpload.Status)

	update := validProjectMutationInput(fixture.category.Id)
	update.Images = []ProjectImageInput{{Url: "/api/project-images/" + newFilename}}
	_, err = UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, fullProjectUpdateInput(update))
	require.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(directory, oldFilename))
	assert.FileExists(t, filepath.Join(directory, newFilename))
	assert.ErrorIs(t, db.First(&model.ProjectImageUpload{}, uploads[0].Id).Error, gorm.ErrRecordNotFound)
	var storedNewUpload model.ProjectImageUpload
	require.NoError(t, db.First(&storedNewUpload, uploads[1].Id).Error)
	assert.Equal(t, model.ProjectImageUploadStatusAttached, storedNewUpload.Status)

	_, err = DeleteProject(project.Id, fixture.owner.Id, common.RoleCommonUser)
	require.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(directory, newFilename))
	assert.ErrorIs(t, db.First(&model.ProjectImageUpload{}, uploads[1].Id).Error, gorm.ErrRecordNotFound)
}

func TestProjectImageCleanupRemovesStaleOrphansAndPreservesReferences(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	directory := t.TempDir()
	t.Setenv("PROJECT_IMAGE_DIR", directory)
	now := time.Now()
	stale := now.Add(-2 * projectImageOrphanGracePeriod)

	referencedFilename := strings.Repeat("a", 32) + ".png"
	staleFilename := strings.Repeat("b", 32) + ".png"
	recentFilename := strings.Repeat("c", 32) + ".png"
	untrackedFilename := strings.Repeat("d", 32) + ".png"
	for _, filename := range []string{referencedFilename, staleFilename, recentFilename, untrackedFilename} {
		require.NoError(t, os.WriteFile(filepath.Join(directory, filename), []byte(filename), 0o600))
	}
	require.NoError(t, os.Chtimes(filepath.Join(directory, untrackedFilename), stale, stale))

	uploads := []model.ProjectImageUpload{
		{UploaderId: fixture.owner.Id, Filename: referencedFilename, Size: 1, MimeType: "image/png", Width: 2, Height: 2, Status: model.ProjectImageUploadStatusAttached},
		{UploaderId: fixture.owner.Id, Filename: staleFilename, Size: 1, MimeType: "image/png", Width: 2, Height: 2, Status: model.ProjectImageUploadStatusPending},
		{UploaderId: fixture.owner.Id, Filename: recentFilename, Size: 1, MimeType: "image/png", Width: 2, Height: 2, Status: model.ProjectImageUploadStatusPending},
	}
	require.NoError(t, db.Create(&uploads).Error)
	require.NoError(t, db.Model(&model.ProjectImageUpload{}).
		Where("id = ?", uploads[0].Id).
		UpdateColumns(map[string]any{"created_at": stale.Unix(), "updated_at": stale.Unix()}).Error)
	require.NoError(t, db.Model(&model.ProjectImageUpload{}).
		Where("id = ?", uploads[1].Id).
		UpdateColumns(map[string]any{"created_at": stale.Unix(), "updated_at": stale.Unix()}).Error)

	project := model.Project{
		OwnerId: fixture.owner.Id, CategoryId: fixture.category.Id, Title: "Referenced image",
		Summary: "Summary", Description: "Description",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&project).Error)
	require.NoError(t, db.Create(&model.ProjectImage{
		ProjectId: project.Id,
		Url:       "/api/project-images/" + referencedFilename,
	}).Error)

	result, err := cleanupProjectImagesAt(context.Background(), now)
	require.NoError(t, err)
	assert.Equal(t, 2, result.DeletedFiles)
	assert.NoFileExists(t, filepath.Join(directory, staleFilename))
	assert.NoFileExists(t, filepath.Join(directory, untrackedFilename))
	assert.FileExists(t, filepath.Join(directory, referencedFilename))
	assert.FileExists(t, filepath.Join(directory, recentFilename))
	var storedReferencedUpload model.ProjectImageUpload
	require.NoError(t, db.First(&storedReferencedUpload, uploads[0].Id).Error)
	assert.Equal(t, model.ProjectImageUploadStatusAttached, storedReferencedUpload.Status)
	assert.ErrorIs(t, db.First(&model.ProjectImageUpload{}, uploads[1].Id).Error, gorm.ErrRecordNotFound)
	require.NoError(t, db.First(&model.ProjectImageUpload{}, uploads[2].Id).Error)
}

func TestProjectImageLifecyclePreservesSharedReferences(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	directory := t.TempDir()
	t.Setenv("PROJECT_IMAGE_DIR", directory)
	filename := strings.Repeat("f", 32) + ".png"
	imageURL := "/api/project-images/" + filename
	require.NoError(t, os.WriteFile(filepath.Join(directory, filename), []byte("shared"), 0o600))
	upload := model.ProjectImageUpload{
		UploaderId: fixture.owner.Id,
		Filename:   filename,
		Size:       6,
		MimeType:   "image/png",
		Width:      2,
		Height:     2,
		Status:     model.ProjectImageUploadStatusPending,
	}
	require.NoError(t, db.Create(&upload).Error)

	firstInput := validProjectMutationInput(fixture.category.Id)
	firstInput.Images = []ProjectImageInput{{Url: imageURL}}
	first, err := CreateProject(fixture.owner.Id, firstInput)
	require.NoError(t, err)
	secondInput := validProjectMutationInput(fixture.category.Id)
	secondInput.Images = []ProjectImageInput{{Url: imageURL}}
	second, err := CreateProject(fixture.other.Id, secondInput)
	require.NoError(t, err)

	_, err = DeleteProject(first.Id, fixture.owner.Id, common.RoleCommonUser)
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(directory, filename))
	var stored model.ProjectImageUpload
	require.NoError(t, db.First(&stored, upload.Id).Error)
	assert.Equal(t, model.ProjectImageUploadStatusAttached, stored.Status)

	_, err = DeleteProject(second.Id, fixture.other.Id, common.RoleCommonUser)
	require.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(directory, filename))
	assert.ErrorIs(t, db.First(&model.ProjectImageUpload{}, upload.Id).Error, gorm.ErrRecordNotFound)
}

func TestProjectImageCleanupDeletesStaleMetadataWhenDirectoryIsMissing(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	directory := filepath.Join(t.TempDir(), "missing")
	t.Setenv("PROJECT_IMAGE_DIR", directory)
	upload := model.ProjectImageUpload{
		UploaderId: fixture.owner.Id,
		Filename:   strings.Repeat("a", 32) + ".png",
		Size:       3,
		MimeType:   "image/png",
		Width:      2,
		Height:     2,
		Status:     model.ProjectImageUploadStatusPending,
	}
	require.NoError(t, db.Create(&upload).Error)
	stale := time.Now().Add(-2 * projectImageOrphanGracePeriod)
	require.NoError(t, db.Model(&model.ProjectImageUpload{}).
		Where("id = ?", upload.Id).
		UpdateColumns(map[string]any{"created_at": stale.Unix(), "updated_at": stale.Unix()}).Error)

	result, err := cleanupProjectImagesAt(context.Background(), time.Now())
	require.NoError(t, err)
	assert.Equal(t, 1, result.DeletedFiles)
	assert.ErrorIs(t, db.First(&model.ProjectImageUpload{}, upload.Id).Error, gorm.ErrRecordNotFound)
}

func TestProjectImageLifecycleCountsAllProjectFieldsAndQueryParameters(t *testing.T) {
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
			directory := t.TempDir()
			t.Setenv("PROJECT_IMAGE_DIR", directory)
			filenames := []string{
				strings.Repeat("1", 32) + ".png",
				strings.Repeat("2", 32) + ".png",
				strings.Repeat("3", 32) + ".png",
			}
			for _, filename := range filenames {
				require.NoError(t, os.WriteFile(filepath.Join(directory, filename), []byte(filename), 0o600))
			}
			uploads := []model.ProjectImageUpload{
				{UploaderId: fixture.owner.Id, Filename: filenames[0], Size: 1, MimeType: "image/png", Width: 2, Height: 2, Status: model.ProjectImageUploadStatusPending},
				{UploaderId: fixture.owner.Id, Filename: filenames[1], Size: 1, MimeType: "image/png", Width: 2, Height: 2, Status: model.ProjectImageUploadStatusPending},
				{UploaderId: fixture.owner.Id, Filename: filenames[2], Size: 1, MimeType: "image/png", Width: 2, Height: 2, Status: model.ProjectImageUploadStatusPending},
			}
			require.NoError(t, db.Create(&uploads).Error)
			stale := time.Now().Add(-2 * projectImageOrphanGracePeriod)
			require.NoError(t, db.Model(&model.ProjectImageUpload{}).
				Where("id IN ?", []int{uploads[0].Id, uploads[1].Id, uploads[2].Id}).
				UpdateColumns(map[string]any{"created_at": stale.Unix(), "updated_at": stale.Unix()}).Error)

			input := validProjectMutationInput(fixture.category.Id)
			input.CoverImageUrl = "/api/project-images/" + filenames[0] + "?v=1"
			input.Members = []ProjectMemberInput{{
				Name: "Avatar Member", Role: "Maintainer",
				AvatarUrl: "/api/project-images/" + filenames[1] + "?v=2",
			}}
			input.Images = []ProjectImageInput{{Url: "/api/project-images/" + filenames[2] + "?v=3"}}
			project, err := CreateProject(fixture.owner.Id, input)
			require.NoError(t, err)

			result, err := cleanupProjectImagesAt(context.Background(), time.Now())
			require.NoError(t, err)
			assert.Zero(t, result.DeletedFiles)
			for _, filename := range filenames {
				assert.FileExists(t, filepath.Join(directory, filename))
			}

			update := input
			update.CoverImageUrl = ""
			update.Members = []ProjectMemberInput{{Name: "No Avatar", Role: "Maintainer"}}
			update.Images = []ProjectImageInput{}
			_, err = UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, fullProjectUpdateInput(update))
			require.NoError(t, err)
			for _, filename := range filenames {
				assert.NoFileExists(t, filepath.Join(directory, filename))
			}
			var remaining int64
			require.NoError(t, db.Model(&model.ProjectImageUpload{}).
				Where("id IN ?", []int{uploads[0].Id, uploads[1].Id, uploads[2].Id}).
				Count(&remaining).Error)
			assert.Zero(t, remaining)
		})
	}
}

func TestProjectImageLifecyclePreservesSharedCoverAndAvatarWithQueries(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	directory := t.TempDir()
	t.Setenv("PROJECT_IMAGE_DIR", directory)
	coverFilename := strings.Repeat("6", 32) + ".png"
	avatarFilename := strings.Repeat("7", 32) + ".png"
	for _, filename := range []string{coverFilename, avatarFilename} {
		require.NoError(t, os.WriteFile(filepath.Join(directory, filename), []byte(filename), 0o600))
	}
	uploads := []model.ProjectImageUpload{
		{UploaderId: fixture.owner.Id, Filename: coverFilename, Size: 1, MimeType: "image/png", Width: 2, Height: 2, Status: model.ProjectImageUploadStatusPending},
		{UploaderId: fixture.owner.Id, Filename: avatarFilename, Size: 1, MimeType: "image/png", Width: 2, Height: 2, Status: model.ProjectImageUploadStatusPending},
	}
	require.NoError(t, db.Create(&uploads).Error)

	firstInput := validProjectMutationInput(fixture.category.Id)
	firstInput.CoverImageUrl = ProjectImageURL(coverFilename) + "?cover=1"
	firstInput.Members = []ProjectMemberInput{{
		Name: "Cover Owner", Role: "Owner",
		AvatarUrl: ProjectImageURL(avatarFilename) + "?avatar=1",
	}}
	firstInput.Images = nil
	first, err := CreateProject(fixture.owner.Id, firstInput)
	require.NoError(t, err)

	secondInput := validProjectMutationInput(fixture.category.Id)
	secondInput.CoverImageUrl = ProjectImageURL(coverFilename) + "?cover=2"
	secondInput.Members = []ProjectMemberInput{{
		Name: "Second Owner", Role: "Owner",
		AvatarUrl: ProjectImageURL(avatarFilename) + "?avatar=2",
	}}
	secondInput.Images = nil
	second, err := CreateProject(fixture.other.Id, secondInput)
	require.NoError(t, err)

	result, err := cleanupProjectImagesAt(context.Background(), time.Now())
	require.NoError(t, err)
	assert.Zero(t, result.DeletedFiles)
	for _, filename := range []string{coverFilename, avatarFilename} {
		assert.FileExists(t, filepath.Join(directory, filename))
	}

	_, err = DeleteProject(first.Id, fixture.owner.Id, common.RoleCommonUser)
	require.NoError(t, err)
	for _, filename := range []string{coverFilename, avatarFilename} {
		assert.FileExists(t, filepath.Join(directory, filename))
	}

	_, err = DeleteProject(second.Id, fixture.other.Id, common.RoleCommonUser)
	require.NoError(t, err)
	for _, filename := range []string{coverFilename, avatarFilename} {
		assert.NoFileExists(t, filepath.Join(directory, filename))
	}
	for _, upload := range uploads {
		assert.ErrorIs(t, db.First(&model.ProjectImageUpload{}, upload.Id).Error, gorm.ErrRecordNotFound)
	}
}

func TestProjectImageLifecycleReplacesSharedCoverAndAvatarWithQueries(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	directory := t.TempDir()
	t.Setenv("PROJECT_IMAGE_DIR", directory)
	oldCoverFilename := strings.Repeat("8", 32) + ".png"
	oldAvatarFilename := strings.Repeat("9", 32) + ".png"
	newCoverFilename := strings.Repeat("a", 32) + ".png"
	newAvatarFilename := strings.Repeat("b", 32) + ".png"
	filenames := []string{oldCoverFilename, oldAvatarFilename, newCoverFilename, newAvatarFilename}
	for _, filename := range filenames {
		require.NoError(t, os.WriteFile(filepath.Join(directory, filename), []byte(filename), 0o600))
	}
	uploads := make([]model.ProjectImageUpload, 0, len(filenames))
	for _, filename := range filenames {
		uploads = append(uploads, model.ProjectImageUpload{
			UploaderId: fixture.owner.Id,
			Filename:   filename,
			Size:       1,
			MimeType:   "image/png",
			Width:      2,
			Height:     2,
			Status:     model.ProjectImageUploadStatusPending,
		})
	}
	require.NoError(t, db.Create(&uploads).Error)

	oldCoverURL := ProjectImageURL(oldCoverFilename) + "?cover=old"
	oldAvatarURL := ProjectImageURL(oldAvatarFilename) + "?avatar=old"
	newCoverURL := ProjectImageURL(newCoverFilename) + "?cover=new"
	newAvatarURL := ProjectImageURL(newAvatarFilename) + "?avatar=new"
	oldInput := validProjectMutationInput(fixture.category.Id)
	oldInput.CoverImageUrl = oldCoverURL
	oldInput.Members = []ProjectMemberInput{{
		Name: "Old Avatar", Role: "Owner", AvatarUrl: oldAvatarURL,
	}}
	oldInput.Images = nil
	first, err := CreateProject(fixture.owner.Id, oldInput)
	require.NoError(t, err)
	second, err := CreateProject(fixture.other.Id, oldInput)
	require.NoError(t, err)

	newMembers := []ProjectMemberInput{{
		Name: "New Avatar", Role: "Owner", AvatarUrl: newAvatarURL,
	}}
	_, err = UpdateProject(first.Id, fixture.owner.Id, common.RoleCommonUser, ProjectUpdateInput{
		CoverImageUrl: &newCoverURL,
		Members:       &newMembers,
	})
	require.NoError(t, err)
	for _, filename := range []string{oldCoverFilename, oldAvatarFilename, newCoverFilename, newAvatarFilename} {
		assert.FileExists(t, filepath.Join(directory, filename))
	}

	_, err = UpdateProject(second.Id, fixture.other.Id, common.RoleCommonUser, ProjectUpdateInput{
		CoverImageUrl: &newCoverURL,
		Members:       &newMembers,
	})
	require.NoError(t, err)
	for _, filename := range []string{oldCoverFilename, oldAvatarFilename} {
		assert.NoFileExists(t, filepath.Join(directory, filename))
	}
	for _, filename := range []string{newCoverFilename, newAvatarFilename} {
		assert.FileExists(t, filepath.Join(directory, filename))
	}
}

func TestProjectImageAttachmentRejectsUploadMarkedForDeletion(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	directory := t.TempDir()
	t.Setenv("PROJECT_IMAGE_DIR", directory)
	filename := strings.Repeat("4", 32) + ".png"
	imageURL := "/api/project-images/" + filename
	require.NoError(t, os.WriteFile(filepath.Join(directory, filename), []byte("image"), 0o600))
	upload := model.ProjectImageUpload{
		UploaderId: fixture.owner.Id,
		Filename:   filename,
		Size:       5,
		MimeType:   "image/png",
		Width:      2,
		Height:     2,
		Status:     model.ProjectImageUploadStatusPending,
	}
	require.NoError(t, db.Create(&upload).Error)
	stale := time.Now().Add(-2 * projectImageOrphanGracePeriod)
	require.NoError(t, db.Model(&model.ProjectImageUpload{}).
		Where("id = ?", upload.Id).
		UpdateColumns(map[string]any{"created_at": stale.Unix(), "updated_at": stale.Unix()}).Error)

	_, err := cleanupProjectImagesAt(context.Background(), time.Now())
	require.NoError(t, err)
	err = db.Transaction(func(tx *gorm.DB) error {
		return markProjectImageReferencesAttached(tx, []string{imageURL})
	})
	assert.ErrorIs(t, err, ErrProjectImageUnavailable)
	assert.NoFileExists(t, filepath.Join(directory, filename))
}

func TestProjectImageAttachmentRejectsMissingAndDeletingUploads(t *testing.T) {
	db := useProjectMutationServiceTestDB(t)
	fixture := seedProjectMutationServiceFixture(t, db)
	missingURL := ProjectImageURL(strings.Repeat("c", 32) + ".png")
	err := db.Transaction(func(tx *gorm.DB) error {
		return markProjectImageReferencesAttached(tx, []string{missingURL})
	})
	assert.ErrorIs(t, err, ErrProjectImageUnavailable)

	filename := strings.Repeat("d", 32) + ".png"
	upload := model.ProjectImageUpload{
		UploaderId: fixture.owner.Id,
		Filename:   filename,
		Size:       1,
		MimeType:   "image/png",
		Width:      2,
		Height:     2,
		Status:     model.ProjectImageUploadStatusDeleting,
	}
	require.NoError(t, db.Create(&upload).Error)
	err = db.Transaction(func(tx *gorm.DB) error {
		return markProjectImageReferencesAttached(tx, []string{ProjectImageURL(filename)})
	})
	assert.ErrorIs(t, err, ErrProjectImageUnavailable)
}

func TestProjectImageCleanupWaitsForInFlightAttachment(t *testing.T) {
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
			directory := t.TempDir()
			t.Setenv("PROJECT_IMAGE_DIR", directory)
			filename := strings.Repeat("5", 32) + ".png"
			imageURL := "/api/project-images/" + filename
			require.NoError(t, os.WriteFile(filepath.Join(directory, filename), []byte("image"), 0o600))
			upload := model.ProjectImageUpload{
				UploaderId: fixture.owner.Id,
				Filename:   filename,
				Size:       5,
				MimeType:   "image/png",
				Width:      2,
				Height:     2,
				Status:     model.ProjectImageUploadStatusPending,
			}
			require.NoError(t, db.Create(&upload).Error)
			stale := time.Now().Add(-2 * projectImageOrphanGracePeriod)
			require.NoError(t, db.Model(&model.ProjectImageUpload{}).
				Where("id = ?", upload.Id).
				UpdateColumns(map[string]any{"created_at": stale.Unix(), "updated_at": stale.Unix()}).Error)

			tx := db.Begin()
			require.NoError(t, tx.Error)
			require.NoError(t, markProjectImageReferencesAttached(tx, []string{imageURL}))
			project := model.Project{
				OwnerId: fixture.owner.Id, CategoryId: fixture.category.Id,
				Title: "Concurrent cover", Summary: "Summary", Description: "Description",
				CoverImageUrl:     imageURL,
				PublicationStatus: model.ProjectPublicationStatusDraft,
				DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
			}
			require.NoError(t, tx.Create(&project).Error)

			started := make(chan struct{})
			type cleanupOutcome struct {
				result ProjectImageCleanupResult
				err    error
			}
			done := make(chan cleanupOutcome, 1)
			go func() {
				close(started)
				result, err := CleanupOrphanProjectImages(context.Background())
				done <- cleanupOutcome{result: result, err: err}
			}()
			<-started
			require.NoError(t, tx.Commit().Error)

			outcome := <-done
			require.NoError(t, outcome.err)
			assert.Zero(t, outcome.result.DeletedFiles)
			assert.FileExists(t, filepath.Join(directory, filename))
			var stored model.ProjectImageUpload
			require.NoError(t, db.First(&stored, upload.Id).Error)
			assert.Equal(t, model.ProjectImageUploadStatusAttached, stored.Status)
		})
	}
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

func TestProjectInvitationDatabaseMatrix(t *testing.T) {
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
			input := validProjectMutationInput(fixture.category.Id)
			input.Members = []ProjectMemberInput{{
				StudentId: fixture.other.StudentId,
				Role:      "Maintainer",
			}}

			project, err := CreateProject(fixture.owner.Id, input)
			require.NoError(t, err)
			invitations, err := ListProjectInvitations(fixture.other.Id)
			require.NoError(t, err)
			require.Len(t, invitations, 1)
			assert.Equal(t, project.Id, invitations[0].ProjectId)

			require.NoError(t, AcceptProjectInvitation(invitations[0].Id, fixture.other.Id))
			publicProject, err := model.GetPublishedProject(project.Id)
			require.NoError(t, err)
			require.Len(t, publicProject.Members, 1)
			assert.Equal(t, fixture.other.DisplayName, publicProject.Members[0].Name)
		})
	}
}

func TestProjectCategoryLockConcurrentDisableAndDelete(t *testing.T) {
	for _, tc := range []struct {
		dialect string
		env     string
	}{
		{dialect: "mysql", env: "TEST_MYSQL_DSN"},
		{dialect: "postgres", env: "TEST_POSTGRES_DSN"},
	} {
		t.Run(tc.dialect, func(t *testing.T) {
			dsn := strings.TrimSpace(os.Getenv(tc.env))
			if dsn == "" {
				t.Skip(tc.env + " is not configured")
			}
			for _, operation := range []string{"update", "create"} {
				for _, action := range []string{"disable", "delete"} {
					t.Run(operation+"/"+action, func(t *testing.T) {
						db := useProjectMutationServiceTestDBDialect(t, tc.dialect, dsn)
						fixture := seedProjectMutationServiceFixture(t, db)
						project, err := CreateProject(fixture.owner.Id, validProjectMutationInput(fixture.category.Id))
						require.NoError(t, err)
						targetCategory := model.ProjectCategory{Name: "Concurrent " + operation + " " + action, Enabled: true}
						require.NoError(t, db.Create(&targetCategory).Error)

						locked := make(chan struct{})
						resume := make(chan struct{})
						var once sync.Once
						callbackName := "project_category_lock_" + operation + "_" + action
						require.NoError(t, db.Callback().Query().After("gorm:query").Register(callbackName, func(tx *gorm.DB) {
							if !strings.HasSuffix(tx.Statement.Table, "project_categories") {
								return
							}
							if _, ok := tx.Statement.Dest.(*model.ProjectCategory); !ok {
								return
							}
							once.Do(func() {
								close(locked)
								<-resume
							})
						}))
						t.Cleanup(func() {
							require.NoError(t, db.Callback().Query().Remove(callbackName))
						})

						serviceDone := make(chan error, 1)
						go func() {
							if operation == "create" {
								input := validProjectMutationInput(targetCategory.Id)
								_, serviceErr := CreateProject(fixture.owner.Id, input)
								serviceDone <- serviceErr
								return
							}
							_, serviceErr := UpdateProject(project.Id, fixture.owner.Id, common.RoleCommonUser, ProjectUpdateInput{
								CategoryId: &targetCategory.Id,
							})
							serviceDone <- serviceErr
						}()
						select {
						case <-locked:
						case <-time.After(10 * time.Second):
							t.Fatal("category lock callback did not run")
						}

						concurrentDone := make(chan error, 1)
						go func() {
							if action == "disable" {
								concurrentDone <- db.Model(&model.ProjectCategory{}).
									Where("id = ?", targetCategory.Id).
									UpdateColumn("enabled", false).Error
								return
							}
							concurrentDone <- model.DeleteProjectCategory(targetCategory.Id)
						}()
						select {
						case err := <-concurrentDone:
							close(resume)
							<-serviceDone
							t.Fatalf("concurrent %s completed before project %s released its category lock: %v", action, operation, err)
						case <-time.After(300 * time.Millisecond):
						}

						close(resume)
						require.NoError(t, <-serviceDone)
						concurrentErr := <-concurrentDone
						if action == "disable" {
							require.NoError(t, concurrentErr)
						} else {
							assert.ErrorIs(t, concurrentErr, model.ErrProjectCategoryInUse)
						}
					})
				}
			}
		})
	}
}
