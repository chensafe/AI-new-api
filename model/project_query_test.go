package model

import (
	"strings"
	"testing"
	"unicode/utf8"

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

func TestProjectPublicListPayload(t *testing.T) {
	db := useProjectQueryTestDB(t, "sqlite")
	owner := User{Username: "payload-owner", Password: "unused", AffCode: "payload-owner"}
	require.NoError(t, db.Create(&owner).Error)
	category := ProjectCategory{Name: "Payload", Description: "Card category", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Payload Project",
		Summary:           "Payload summary",
		Description:       "Large detail-only markdown",
		CoverImageUrl:     "https://example.com/cover.png",
		RepositoryUrl:     "https://example.com/repo",
		DemoUrl:           "https://example.com/demo",
		DocsUrl:           "https://example.com/docs",
		ContactUrl:        "https://example.com/contact",
		TechStack:         "Go",
		Tags:              "payload",
		RecruitingRoles:   "Maintainer",
		PublicationStatus: ProjectPublicationStatusPublished,
		DevelopmentStatus: ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&project).Error)
	for i := 1; i <= 4; i++ {
		require.NoError(t, db.Create(&ProjectMember{
			ProjectId:  project.Id,
			UserId:     owner.Id,
			Name:       "Member " + string(rune('0'+i)),
			StudentId:  "student-id",
			Role:       "Maintainer",
			AvatarUrl:  "https://example.com/avatar.png",
			ProfileUrl: "https://example.com/profile",
			SortOrder:  i,
		}).Error)
	}

	projects, total, err := ListPublishedProjects(ProjectListOptions{Page: 1, PageSize: 20})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	require.Len(t, projects, 1)
	listed := projects[0]
	assert.Empty(t, listed.Description)
	assert.Empty(t, listed.RepositoryUrl)
	assert.Empty(t, listed.DemoUrl)
	assert.Empty(t, listed.DocsUrl)
	assert.Empty(t, listed.ContactUrl)
	assert.Empty(t, listed.RecruitingRoles)
	assert.Empty(t, listed.SearchText)
	assert.Empty(t, listed.TechStackKey)
	assert.Empty(t, listed.TagsKey)
	assert.Equal(t, category.Id, listed.Category.Id)
	assert.Equal(t, category.Name, listed.Category.Name)
	require.Len(t, listed.Members, 3)
	for _, member := range listed.Members {
		assert.Empty(t, member.Role)
		assert.Empty(t, member.StudentId)
		assert.Empty(t, member.ProfileUrl)
		assert.NotEmpty(t, member.Name)
		assert.NotEmpty(t, member.AvatarUrl)
	}
}

func TestProjectPublicDatabaseMatrix(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := useProjectQueryTestDB(t, dialect)
			fixture := seedProjectQueryFixture(t, db)
			require.NoError(t, db.Create(&ProjectMember{
				ProjectId: fixture.alpha.Id,
				UserId:    fixture.owner.Id,
				Status:    ProjectMemberStatusPending,
				Name:      "Pending Member",
				Role:      "Maintainer",
				SortOrder: 2,
			}).Error)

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
			assert.NotEqual(t, "Pending Member", project.Members[0].Name)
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

			for _, search := range []string{"alpha", "CAFÉ", "cafe", "Cafe\u0301", "中文项目", "full", "bang!", "100%", "a_b", "mixedcase"} {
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
				{name: "accent-folded", value: "cafe"},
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
			for _, tc := range []struct {
				name string
				opts ProjectListOptions
			}{
				{name: "unrelated search", opts: ProjectListOptions{Search: "coffee", Page: 1, PageSize: 20}},
				{name: "unrelated technology", opts: ProjectListOptions{Technology: "coffee", Page: 1, PageSize: 20}},
				{name: "unrelated tag", opts: ProjectListOptions{Tag: "coffee", Page: 1, PageSize: 20}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					projects, total, err := ListPublishedProjects(tc.opts)
					require.NoError(t, err)
					assert.Zero(t, total)
					assert.Empty(t, projects)
				})
			}

			mixed.Title = "Updated CAFÉ Search"
			require.NoError(t, db.Save(&mixed).Error)
			assert.Contains(t, mixed.SearchText, "updated cafe search")

			require.NoError(t, db.Model(&Project{}).
				Where("id = ?", mixed.Id).
				Update("summary", "Fresh Partial Summary").Error)
			require.NoError(t, db.Model(&Project{}).
				Where("id = ?", mixed.Id).
				Updates(map[string]any{
					"title":      "Rust CAFÉ Project",
					"tech_stack": "Rust, CAFÉ",
					"tags":       "systems, Café",
				}).Error)
			for _, tc := range []struct {
				name string
				opts ProjectListOptions
			}{
				{name: "partial summary search", opts: ProjectListOptions{Search: "fresh partial summary", Page: 1, PageSize: 20}},
				{name: "partial title search", opts: ProjectListOptions{Search: "rust cafe", Page: 1, PageSize: 20}},
				{name: "partial technology filter", opts: ProjectListOptions{Technology: "rust", Page: 1, PageSize: 20}},
				{name: "partial tag filter", opts: ProjectListOptions{Tag: "systems", Page: 1, PageSize: 20}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					projects, total, err := ListPublishedProjects(tc.opts)
					require.NoError(t, err)
					assert.EqualValues(t, 1, total)
					require.Len(t, projects, 1)
					assert.Equal(t, mixed.Id, projects[0].Id)
				})
			}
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
			assert.Contains(t, migrated.SearchText, "legacy cafe 中文项目 full 100% a_b")
			assert.Equal(t, ",100%,a_b,ai,cafe,中文,", migrated.TechStackKey)
			assert.Equal(t, ",100%,a_b,ai,cafe,中文,中文标签,", migrated.TagsKey)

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

func TestProjectPublicDescriptionBudgetMatrix(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := useProjectQueryTestDB(t, dialect)
			owner := User{Username: "budget-owner-" + dialect, Password: "unused", AffCode: "budget-owner-" + dialect}
			require.NoError(t, db.Create(&owner).Error)
			category := ProjectCategory{Name: "Budget " + dialect, Enabled: true}
			require.NoError(t, db.Create(&category).Error)

			valid := Project{
				OwnerId:           owner.Id,
				CategoryId:        category.Id,
				Title:             "Maximum Description",
				Summary:           "Budget boundary",
				Description:       strings.Repeat("a", ProjectDescriptionMaxBytes),
				PublicationStatus: ProjectPublicationStatusPublished,
				DevelopmentStatus: ProjectDevelopmentStatusMaintained,
			}
			require.NoError(t, db.Create(&valid).Error)
			assert.Len(t, valid.Description, ProjectDescriptionMaxBytes)

			tooLarge := valid
			tooLarge.Id = 0
			tooLarge.Title = "Too Large Description"
			tooLarge.Description += "a"
			assert.ErrorIs(t, db.Create(&tooLarge).Error, ErrProjectDescriptionTooLong)

			updateErr := db.Model(&Project{}).
				Where("id = ?", valid.Id).
				Update("description", tooLarge.Description).Error
			assert.ErrorIs(t, updateErr, ErrProjectDescriptionTooLong)
			var stored Project
			require.NoError(t, db.First(&stored, valid.Id).Error)
			assert.Len(t, stored.Description, ProjectDescriptionMaxBytes)

			tooLargeSearch := Project{
				OwnerId:           owner.Id,
				CategoryId:        category.Id,
				Title:             "Too Large Search",
				Summary:           "Search budget boundary",
				Description:       "Valid description",
				TechStack:         strings.Repeat("a", 40*1024),
				Tags:              strings.Repeat("b", 40*1024),
				PublicationStatus: ProjectPublicationStatusPublished,
				DevelopmentStatus: ProjectDevelopmentStatusMaintained,
			}
			assert.ErrorIs(t, db.Create(&tooLargeSearch).Error, ErrProjectSearchTextTooLong)

			updateSearchErr := db.Model(&Project{}).
				Where("id = ?", valid.Id).
				Updates(map[string]any{
					"tech_stack": strings.Repeat("a", 40*1024),
					"tags":       strings.Repeat("b", 40*1024),
				}).Error
			assert.ErrorIs(t, updateSearchErr, ErrProjectSearchTextTooLong)
			require.NoError(t, db.First(&stored, valid.Id).Error)
			assert.Empty(t, stored.TechStack)
			assert.Empty(t, stored.Tags)

			tooLargeTechStackKey := Project{
				OwnerId:           owner.Id,
				CategoryId:        category.Id,
				Title:             "Too Large Tech Stack Key",
				Summary:           "Key budget boundary",
				Description:       "Valid description",
				TechStack:         strings.Repeat("c", ProjectTechStackKeyMaxBytes-1),
				PublicationStatus: ProjectPublicationStatusPublished,
				DevelopmentStatus: ProjectDevelopmentStatusMaintained,
			}
			assert.ErrorIs(t, db.Create(&tooLargeTechStackKey).Error, ErrProjectTechStackKeyTooLong)

			tooLargeTagsKey := Project{
				OwnerId:           owner.Id,
				CategoryId:        category.Id,
				Title:             "Too Large Tags Key",
				Summary:           "Key budget boundary",
				Description:       "Valid description",
				Tags:              strings.Repeat("d", ProjectTagsKeyMaxBytes-1),
				PublicationStatus: ProjectPublicationStatusPublished,
				DevelopmentStatus: ProjectDevelopmentStatusMaintained,
			}
			assert.ErrorIs(t, db.Create(&tooLargeTagsKey).Error, ErrProjectTagsKeyTooLong)

			updateTechStackKeyErr := db.Model(&Project{}).
				Where("id = ?", valid.Id).
				Update("tech_stack", strings.Repeat("e", ProjectTechStackKeyMaxBytes-1)).Error
			assert.ErrorIs(t, updateTechStackKeyErr, ErrProjectTechStackKeyTooLong)

			updateTagsKeyErr := db.Model(&Project{}).
				Where("id = ?", valid.Id).
				Update("tags", strings.Repeat("f", ProjectTagsKeyMaxBytes-1)).Error
			assert.ErrorIs(t, updateTagsKeyErr, ErrProjectTagsKeyTooLong)
			require.NoError(t, db.First(&stored, valid.Id).Error)
			assert.Empty(t, stored.TechStack)
			assert.Empty(t, stored.Tags)
		})
	}
}

func TestProjectPublicLegacyBudgetMigrationMatrix(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := openProjectTestDB(t, dialect)
			require.NoError(t, db.AutoMigrate(&User{}, &ProjectCategory{}))
			require.NoError(t, db.Create(&User{
				Id: 1, Username: "legacy-budget-owner-" + dialect, Password: "unused",
				AffCode: "legacy-budget-owner-" + dialect,
			}).Error)
			require.NoError(t, db.Create(&ProjectCategory{
				Id: 1, Name: "Legacy Budget " + dialect, Enabled: true,
			}).Error)
			legacyProjectSearchTableName = db.NamingStrategy.TableName("Project")
			require.NoError(t, db.AutoMigrate(&legacyProjectSearchProject{}))

			oversizedDescription := strings.Repeat("a", ProjectDescriptionMaxBytes) + "中"
			descriptionLegacy := legacyProjectSearchProject{
				OwnerId:           1,
				CategoryId:        1,
				Title:             "",
				Summary:           "",
				Description:       oversizedDescription,
				PublicationStatus: ProjectPublicationStatusPublished,
				DevelopmentStatus: ProjectDevelopmentStatusMaintained,
			}
			require.NoError(t, db.Create(&descriptionLegacy).Error)

			largeListFields := legacyProjectSearchProject{
				OwnerId:           1,
				CategoryId:        1,
				Title:             "Legacy large lists",
				Summary:           "Search budget migration",
				Description:       "Stored description remains unchanged",
				TechStack:         strings.Repeat("a", 40*1024),
				Tags:              strings.Repeat("b", 20*1024) + strings.Repeat("中", 15_000),
				PublicationStatus: ProjectPublicationStatusPublished,
				DevelopmentStatus: ProjectDevelopmentStatusMaintained,
			}
			require.NoError(t, db.Create(&largeListFields).Error)

			keyCases := []struct {
				name     string
				maxBytes int
				field    string
				project  legacyProjectSearchProject
			}{
				{
					name:     "tech stack key exact boundary",
					maxBytes: ProjectTechStackKeyMaxBytes,
					field:    "tech_stack",
					project:  legacyProjectSearchProject{TechStack: strings.Repeat("a", ProjectTechStackKeyMaxBytes-2)},
				},
				{
					name:     "tech stack key one byte over",
					maxBytes: ProjectTechStackKeyMaxBytes,
					field:    "tech_stack",
					project:  legacyProjectSearchProject{TechStack: strings.Repeat("b", ProjectTechStackKeyMaxBytes-1)},
				},
				{
					name:     "tech stack key UTF-8 boundary",
					maxBytes: ProjectTechStackKeyMaxBytes,
					field:    "tech_stack",
					project:  legacyProjectSearchProject{TechStack: strings.Repeat("c", ProjectTechStackKeyMaxBytes-3) + "中"},
				},
				{
					name:     "tags key exact boundary",
					maxBytes: ProjectTagsKeyMaxBytes,
					field:    "tags",
					project:  legacyProjectSearchProject{Tags: strings.Repeat("d", ProjectTagsKeyMaxBytes-2)},
				},
				{
					name:     "tags key one byte over",
					maxBytes: ProjectTagsKeyMaxBytes,
					field:    "tags",
					project:  legacyProjectSearchProject{Tags: strings.Repeat("e", ProjectTagsKeyMaxBytes-1)},
				},
				{
					name:     "tags key UTF-8 boundary",
					maxBytes: ProjectTagsKeyMaxBytes,
					field:    "tags",
					project:  legacyProjectSearchProject{Tags: strings.Repeat("f", ProjectTagsKeyMaxBytes-3) + "中"},
				},
			}
			for i := range keyCases {
				keyCases[i].project.OwnerId = 1
				keyCases[i].project.CategoryId = 1
				keyCases[i].project.Title = keyCases[i].name
				keyCases[i].project.Description = "Stored description remains unchanged"
				keyCases[i].project.PublicationStatus = ProjectPublicationStatusPublished
				keyCases[i].project.DevelopmentStatus = ProjectDevelopmentStatusMaintained
				require.NoError(t, db.Create(&keyCases[i].project).Error)
			}

			require.NoError(t, migrateProjectSearchFields(db))
			require.NoError(t, migrateProjectSearchFields(db))

			var migratedDescription Project
			require.NoError(t, db.Unscoped().First(&migratedDescription, descriptionLegacy.Id).Error)
			assert.Equal(t, oversizedDescription, migratedDescription.Description)
			assert.LessOrEqual(t, len([]byte(migratedDescription.SearchText)), ProjectSearchTextMaxBytes)
			assert.Greater(t, len([]byte(migratedDescription.SearchText)), ProjectDescriptionMaxBytes)
			assert.True(t, utf8.ValidString(migratedDescription.SearchText))

			var migratedLists Project
			require.NoError(t, db.Unscoped().First(&migratedLists, largeListFields.Id).Error)
			assert.Equal(t, largeListFields.Description, migratedLists.Description)
			assert.LessOrEqual(t, len([]byte(migratedLists.SearchText)), ProjectSearchTextMaxBytes)
			assert.Greater(t, len([]byte(migratedLists.SearchText)), ProjectSearchTextMaxBytes-utf8.UTFMax)
			assert.True(t, utf8.ValidString(migratedLists.SearchText))

			keyStable := make(map[string]string, len(keyCases))
			for _, keyCase := range keyCases {
				var migrated Project
				require.NoError(t, db.Unscoped().First(&migrated, keyCase.project.Id).Error)
				actual := migrated.TechStackKey
				if keyCase.field == "tags" {
					actual = migrated.TagsKey
					assert.Equal(t, keyCase.project.Tags, migrated.Tags)
				} else {
					assert.Equal(t, keyCase.project.TechStack, migrated.TechStack)
				}
				assert.LessOrEqual(t, len([]byte(actual)), keyCase.maxBytes)
				assert.True(t, utf8.ValidString(actual))
				assert.True(t, strings.HasPrefix(actual, ","))
				assert.True(t, strings.HasSuffix(actual, ","))
				if strings.Contains(keyCase.name, "exact boundary") {
					assert.Len(t, actual, keyCase.maxBytes)
				}
				if strings.Contains(keyCase.name, "one byte over") {
					assert.Len(t, actual, keyCase.maxBytes)
				}
				if strings.Contains(keyCase.name, "UTF-8 boundary") {
					assert.Greater(t, len([]byte(actual)), keyCase.maxBytes-utf8.UTFMax)
				}
				keyStable[keyCase.name] = actual
			}

			descriptionStable := migratedDescription.SearchText
			listsStable := migratedLists.SearchText
			require.NoError(t, migrateProjectSearchFields(db))
			require.NoError(t, db.Unscoped().First(&migratedDescription, descriptionLegacy.Id).Error)
			require.NoError(t, db.Unscoped().First(&migratedLists, largeListFields.Id).Error)
			assert.Equal(t, descriptionStable, migratedDescription.SearchText)
			assert.Equal(t, listsStable, migratedLists.SearchText)
			for _, keyCase := range keyCases {
				var migrated Project
				require.NoError(t, db.Unscoped().First(&migrated, keyCase.project.Id).Error)
				actual := migrated.TechStackKey
				if keyCase.field == "tags" {
					actual = migrated.TagsKey
				}
				assert.Equal(t, keyStable[keyCase.name], actual)
			}
		})
	}
}
