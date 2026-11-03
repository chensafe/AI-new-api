package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type projectQueryFixture struct {
	owner    User
	tools    ProjectCategory
	design   ProjectCategory
	disabled ProjectCategory
	alpha    Project
	beta     Project
	gamma    Project
	draft    Project
	unlisted Project
}

type legacyProjectSearchProject struct {
	Id                int                      `gorm:"primaryKey"`
	OwnerId           int                      `gorm:"not null;index"`
	CategoryId        int                      `gorm:"index"`
	Title             string                   `gorm:"size:160;not null"`
	Summary           string                   `gorm:"size:500;not null"`
	Description       string                   `gorm:"type:text;not null"`
	CoverImageUrl     string                   `gorm:"size:1024"`
	RepositoryUrl     string                   `gorm:"size:1024"`
	DemoUrl           string                   `gorm:"size:1024"`
	DocsUrl           string                   `gorm:"size:1024"`
	ContactUrl        string                   `gorm:"size:1024"`
	TechStack         string                   `gorm:"type:text"`
	Tags              string                   `gorm:"type:text"`
	RecruitingRoles   string                   `gorm:"type:text"`
	PublicationStatus ProjectPublicationStatus `gorm:"size:16;not null"`
	DevelopmentStatus ProjectDevelopmentStatus `gorm:"size:16;not null"`
	LikeCount         int64                    `gorm:"not null;default:0"`
	ViewCount         int64                    `gorm:"not null;default:0"`
	CreatedAt         int64                    `gorm:"autoCreateTime"`
	UpdatedAt         int64                    `gorm:"autoUpdateTime"`
	DeletedAt         gorm.DeletedAt           `gorm:"index"`
}

var legacyProjectSearchTableName string

func (legacyProjectSearchProject) TableName() string {
	return legacyProjectSearchTableName
}

func seedProjectQueryFixture(t *testing.T, db *gorm.DB) projectQueryFixture {
	t.Helper()

	fixture := projectQueryFixture{
		owner: User{
			Username:    "2401170103",
			Password:    "unused",
			DisplayName: "Project Owner",
			StudentId:   "2401170103",
			AffCode:     "project-query-owner",
		},
		tools:    ProjectCategory{Name: "Developer Tools", SortOrder: 2, Enabled: true},
		design:   ProjectCategory{Name: "Design", SortOrder: 1, Enabled: true},
		disabled: ProjectCategory{Name: "Hidden", SortOrder: 3, Enabled: false},
	}
	require.NoError(t, db.Create(&fixture.owner).Error)
	require.NoError(t, db.Create(&fixture.tools).Error)
	require.NoError(t, db.Create(&fixture.design).Error)
	require.NoError(t, db.Create(&fixture.disabled).Error)

	fixture.alpha = Project{
		OwnerId:           fixture.owner.Id,
		CategoryId:        fixture.tools.Id,
		Title:             "Alpha Go Toolkit",
		Summary:           "A websocket helper for local development",
		Description:       "Includes the unique needlephrase for public search.",
		TechStack:         "Go, React",
		Tags:              "developer-tools, websocket",
		PublicationStatus: ProjectPublicationStatusPublished,
		DevelopmentStatus: ProjectDevelopmentStatusDeveloping,
		LikeCount:         10,
		ViewCount:         50,
		CreatedAt:         100,
	}
	fixture.beta = Project{
		OwnerId:           fixture.owner.Id,
		CategoryId:        fixture.design.Id,
		Title:             "Beta Design System",
		Summary:           "Reusable interface foundations",
		Description:       "A maintained design system.",
		TechStack:         "TypeScript, React",
		Tags:              "design, ui",
		PublicationStatus: ProjectPublicationStatusPublished,
		DevelopmentStatus: ProjectDevelopmentStatusMaintained,
		LikeCount:         30,
		ViewCount:         5,
		CreatedAt:         200,
	}
	fixture.gamma = Project{
		OwnerId:           fixture.owner.Id,
		CategoryId:        fixture.tools.Id,
		Title:             "Gamma Data Studio",
		Summary:           "A recruiting data project",
		Description:       "Collaboration is open.",
		TechStack:         "Django, Python",
		Tags:              "data, ai",
		PublicationStatus: ProjectPublicationStatusPublished,
		DevelopmentStatus: ProjectDevelopmentStatusRecruiting,
		LikeCount:         20,
		ViewCount:         100,
		CreatedAt:         300,
	}
	fixture.draft = Project{
		OwnerId:           fixture.owner.Id,
		CategoryId:        fixture.tools.Id,
		Title:             "Draft needlephrase",
		Summary:           "Must never be publicly visible",
		Description:       "Draft description",
		TechStack:         "Go",
		Tags:              "draft",
		PublicationStatus: ProjectPublicationStatusDraft,
		DevelopmentStatus: ProjectDevelopmentStatusDeveloping,
		CreatedAt:         400,
	}
	fixture.unlisted = Project{
		OwnerId:           fixture.owner.Id,
		CategoryId:        fixture.tools.Id,
		Title:             "Unlisted needlephrase",
		Summary:           "Must never be publicly visible",
		Description:       "Unlisted description",
		TechStack:         "Go",
		Tags:              "unlisted",
		PublicationStatus: ProjectPublicationStatusUnlisted,
		DevelopmentStatus: ProjectDevelopmentStatusDeveloping,
		CreatedAt:         500,
	}
	for _, project := range []*Project{
		&fixture.alpha,
		&fixture.beta,
		&fixture.gamma,
		&fixture.draft,
		&fixture.unlisted,
	} {
		require.NoError(t, db.Create(project).Error)
	}

	member := ProjectMember{
		ProjectId: fixture.alpha.Id,
		UserId:    fixture.owner.Id,
		Name:      fixture.owner.DisplayName,
		StudentId: fixture.owner.StudentId,
		Role:      "Maintainer",
		SortOrder: 1,
	}
	image := ProjectImage{
		ProjectId: fixture.alpha.Id,
		Url:       "https://example.com/alpha.png",
		SortOrder: 1,
	}
	require.NoError(t, db.Create(&member).Error)
	require.NoError(t, db.Create(&image).Error)

	return fixture
}

func projectQueryIDs(projects []Project) []int {
	ids := make([]int, 0, len(projects))
	for _, project := range projects {
		ids = append(ids, project.Id)
	}
	return ids
}

func useProjectQueryTestDB(t *testing.T, dialect string) *gorm.DB {
	t.Helper()
	db := openProjectTestDB(t, dialect)
	migrateProjectTestModels(t, db)
	previous := DB
	DB = db
	t.Cleanup(func() {
		DB = previous
	})
	return db
}

func TestProjectPublicVisibilityAndFilters(t *testing.T) {
	db := useProjectQueryTestDB(t, "sqlite")
	fixture := seedProjectQueryFixture(t, db)

	t.Run("published only", func(t *testing.T) {
		projects, total, err := ListPublishedProjects(ProjectListOptions{Page: 1, PageSize: 20})
		require.NoError(t, err)
		assert.EqualValues(t, 3, total)
		assert.Equal(t, []int{fixture.gamma.Id, fixture.beta.Id, fixture.alpha.Id}, projectQueryIDs(projects))
	})

	t.Run("search", func(t *testing.T) {
		projects, total, err := ListPublishedProjects(ProjectListOptions{Search: "NEEDLEPHRASE", Page: 1, PageSize: 20})
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		require.Len(t, projects, 1)
		assert.Equal(t, fixture.alpha.Id, projects[0].Id)
	})

	t.Run("category", func(t *testing.T) {
		projects, total, err := ListPublishedProjects(ProjectListOptions{CategoryId: fixture.tools.Id, Page: 1, PageSize: 20})
		require.NoError(t, err)
		assert.EqualValues(t, 2, total)
		assert.ElementsMatch(t, []int{fixture.alpha.Id, fixture.gamma.Id}, projectQueryIDs(projects))
	})

	t.Run("technology", func(t *testing.T) {
		projects, total, err := ListPublishedProjects(ProjectListOptions{Technology: "react", Page: 1, PageSize: 20})
		require.NoError(t, err)
		assert.EqualValues(t, 2, total)
		assert.ElementsMatch(t, []int{fixture.alpha.Id, fixture.beta.Id}, projectQueryIDs(projects))
	})

	t.Run("technology matches a list item", func(t *testing.T) {
		projects, total, err := ListPublishedProjects(ProjectListOptions{Technology: "Go", Page: 1, PageSize: 20})
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		require.Len(t, projects, 1)
		assert.Equal(t, fixture.alpha.Id, projects[0].Id)
	})

	t.Run("tag", func(t *testing.T) {
		projects, total, err := ListPublishedProjects(ProjectListOptions{Tag: "AI", Page: 1, PageSize: 20})
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		require.Len(t, projects, 1)
		assert.Equal(t, fixture.gamma.Id, projects[0].Id)
	})

	t.Run("development status", func(t *testing.T) {
		projects, total, err := ListPublishedProjects(ProjectListOptions{
			DevelopmentStatus: ProjectDevelopmentStatusMaintained,
			Page:              1,
			PageSize:          20,
		})
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		require.Len(t, projects, 1)
		assert.Equal(t, fixture.beta.Id, projects[0].Id)
	})
}

func TestProjectPublicSortsAndPagination(t *testing.T) {
	db := useProjectQueryTestDB(t, "sqlite")
	fixture := seedProjectQueryFixture(t, db)

	for _, tc := range []struct {
		name string
		sort string
		want []int
	}{
		{name: "latest", sort: "latest", want: []int{fixture.gamma.Id, fixture.beta.Id, fixture.alpha.Id}},
		{name: "likes", sort: "likes", want: []int{fixture.beta.Id, fixture.gamma.Id, fixture.alpha.Id}},
		{name: "views", sort: "views", want: []int{fixture.gamma.Id, fixture.alpha.Id, fixture.beta.Id}},
		{name: "unknown falls back to latest", sort: "popular", want: []int{fixture.gamma.Id, fixture.beta.Id, fixture.alpha.Id}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			projects, total, err := ListPublishedProjects(ProjectListOptions{Sort: tc.sort, Page: 1, PageSize: 20})
			require.NoError(t, err)
			assert.EqualValues(t, 3, total)
			assert.Equal(t, tc.want, projectQueryIDs(projects))
		})
	}

	t.Run("pagination", func(t *testing.T) {
		first, total, err := ListPublishedProjects(ProjectListOptions{Page: 1, PageSize: 2})
		require.NoError(t, err)
		assert.EqualValues(t, 3, total)
		assert.Equal(t, []int{fixture.gamma.Id, fixture.beta.Id}, projectQueryIDs(first))

		second, total, err := ListPublishedProjects(ProjectListOptions{Page: 2, PageSize: 2})
		require.NoError(t, err)
		assert.EqualValues(t, 3, total)
		assert.Equal(t, []int{fixture.alpha.Id}, projectQueryIDs(second))
	})
}

func TestProjectPublicDetailAndCategories(t *testing.T) {
	db := useProjectQueryTestDB(t, "sqlite")
	fixture := seedProjectQueryFixture(t, db)

	project, err := GetPublishedProject(fixture.alpha.Id)
	require.NoError(t, err)
	assert.Equal(t, fixture.alpha.Title, project.Title)
	assert.Equal(t, fixture.tools.Id, project.Category.Id)
	require.Len(t, project.Members, 1)
	assert.Equal(t, "Maintainer", project.Members[0].Role)
	require.Len(t, project.Images, 1)
	assert.Equal(t, "https://example.com/alpha.png", project.Images[0].Url)

	_, err = GetPublishedProject(fixture.draft.Id)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	_, err = GetPublishedProject(fixture.unlisted.Id)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)

	categories, err := ListEnabledProjectCategories()
	require.NoError(t, err)
	require.Len(t, categories, 2)
	assert.Equal(t, []string{"Design", "Developer Tools"}, []string{categories[0].Name, categories[1].Name})
}

func TestProjectPublicDatabaseMatrix(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := useProjectQueryTestDB(t, dialect)
			fixture := seedProjectQueryFixture(t, db)

			projects, total, err := ListPublishedProjects(ProjectListOptions{
				Technology: "React",
				Sort:       "likes",
				Page:       1,
				PageSize:   1,
			})
			require.NoError(t, err)
			assert.EqualValues(t, 2, total)
			require.Len(t, projects, 1)
			assert.Equal(t, fixture.beta.Id, projects[0].Id)

			project, err := GetPublishedProject(fixture.alpha.Id)
			require.NoError(t, err)
			require.Len(t, project.Members, 1)
			require.Len(t, project.Images, 1)
			assert.Equal(t, fixture.tools.Id, project.Category.Id)

			categories, err := ListEnabledProjectCategories()
			require.NoError(t, err)
			assert.Len(t, categories, 2)
		})
	}
}

func TestProjectPublicNormalizedSearchMatrix(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := useProjectQueryTestDB(t, dialect)
			owner := User{Username: "normalized-owner-" + dialect, Password: "unused", AffCode: "normalized-owner-" + dialect}
			require.NoError(t, db.Create(&owner).Error)
			category := ProjectCategory{Name: "Normalized " + dialect, Enabled: true}
			require.NoError(t, db.Create(&category).Error)

			mixed := Project{
				OwnerId:           owner.Id,
				CategoryId:        category.Id,
				Title:             "Alpha CAFÉ 中文项目 ＦＵＬＬ Bang! 100% a_b MixedCase",
				Summary:           "Mixed normalized search text",
				Description:       "Literal percent 100% and underscore a_b",
				TechStack:         "Café, 中文, ＡＩ, 100%, a_b",
				Tags:              "CAFÉ, 中文, 中文标签, AI, 100%, a_b",
				PublicationStatus: ProjectPublicationStatusPublished,
				DevelopmentStatus: ProjectDevelopmentStatusMaintained,
				CreatedAt:         100,
			}
			negative := Project{
				OwnerId:           owner.Id,
				CategoryId:        category.Id,
				Title:             "100X aXb unrelated",
				Summary:           "Must not match escaped wildcard searches",
				Description:       "No literal wildcard search terms",
				TechStack:         "100X, aXb",
				Tags:              "100X, aXb",
				PublicationStatus: ProjectPublicationStatusPublished,
				DevelopmentStatus: ProjectDevelopmentStatusMaintained,
				CreatedAt:         200,
			}
			require.NoError(t, db.Create(&mixed).Error)
			require.NoError(t, db.Create(&negative).Error)
			assert.NotEmpty(t, mixed.SearchText)
			assert.NotEmpty(t, mixed.TechStackKey)
			assert.NotEmpty(t, mixed.TagsKey)

			for _, search := range []string{"alpha", "CAFÉ", "中文项目", "full", "bang!", "100%", "a_b", "mixedcase"} {
				t.Run("search "+search, func(t *testing.T) {
					projects, total, err := ListPublishedProjects(ProjectListOptions{Search: search, Page: 1, PageSize: 20})
					require.NoError(t, err)
					assert.EqualValues(t, 1, total)
					require.Len(t, projects, 1)
					assert.Equal(t, mixed.Id, projects[0].Id)
				})
			}
			for _, tc := range []struct {
				name  string
				value string
			}{
				{name: "accented", value: "café"},
				{name: "cjk", value: "中文"},
				{name: "full-width", value: "ai"},
				{name: "percent", value: "100%"},
				{name: "underscore", value: "A_B"},
			} {
				t.Run("technology "+tc.name, func(t *testing.T) {
					projects, total, err := ListPublishedProjects(ProjectListOptions{Technology: tc.value, Page: 1, PageSize: 20})
					require.NoError(t, err)
					assert.EqualValues(t, 1, total)
					require.Len(t, projects, 1)
					assert.Equal(t, mixed.Id, projects[0].Id)
				})
				t.Run("tag "+tc.name, func(t *testing.T) {
					projects, total, err := ListPublishedProjects(ProjectListOptions{Tag: tc.value, Page: 1, PageSize: 20})
					require.NoError(t, err)
					assert.EqualValues(t, 1, total)
					require.Len(t, projects, 1)
					assert.Equal(t, mixed.Id, projects[0].Id)
				})
			}

			mixed.Title = "Updated CAFÉ Search"
			require.NoError(t, db.Save(&mixed).Error)
			assert.Contains(t, mixed.SearchText, "updated café search")
		})
	}
}

func TestProjectPublicNormalizedMigrationMatrix(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := openProjectTestDB(t, dialect)
			require.NoError(t, db.AutoMigrate(&User{}, &ProjectCategory{}))
			require.NoError(t, db.Create(&User{
				Id: 1, Username: "legacy-owner-" + dialect, Password: "unused", AffCode: "legacy-owner-" + dialect,
			}).Error)
			require.NoError(t, db.Create(&ProjectCategory{
				Id: 1, Name: "Legacy Category " + dialect, Enabled: true,
			}).Error)
			legacyProjectSearchTableName = db.NamingStrategy.TableName("Project")
			require.NoError(t, db.AutoMigrate(&legacyProjectSearchProject{}))
			legacy := legacyProjectSearchProject{
				OwnerId:           1,
				CategoryId:        1,
				Title:             "Legacy CAFÉ 中文项目 ＦＵＬＬ 100% a_b",
				Summary:           "Legacy summary",
				Description:       "Legacy description",
				TechStack:         "Café, 中文, ＡＩ, 100%, a_b",
				Tags:              "CAFÉ, 中文, 中文标签, AI, 100%, a_b",
				PublicationStatus: ProjectPublicationStatusPublished,
				DevelopmentStatus: ProjectDevelopmentStatusMaintained,
			}
			require.NoError(t, db.Create(&legacy).Error)

			require.NoError(t, migrateProjectSearchFields(db))
			require.NoError(t, migrateProjectSearchFields(db))
			var migrated Project
			require.NoError(t, db.Unscoped().First(&migrated, legacy.Id).Error)
			assert.Contains(t, migrated.SearchText, "legacy café 中文项目 full 100% a_b")
			assert.Equal(t, ",100%,a_b,ai,café,中文,", migrated.TechStackKey)
			assert.Equal(t, ",100%,a_b,ai,café,中文,中文标签,", migrated.TagsKey)

			require.NoError(t, db.AutoMigrate(&Project{}))
			require.NoError(t, migrateProjectSearchFields(db))
			var repeated Project
			require.NoError(t, db.Unscoped().First(&repeated, legacy.Id).Error)
			assert.Equal(t, migrated.SearchText, repeated.SearchText)
			assert.Equal(t, migrated.TechStackKey, repeated.TechStackKey)
			assert.Equal(t, migrated.TagsKey, repeated.TagsKey)
		})
	}
}
