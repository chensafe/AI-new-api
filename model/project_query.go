package model

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	projectTextFolder        = cases.Fold()
	projectIDEqualityPattern = regexp.MustCompile("(?i)(?:^|[\\s(])(?:[`\"]?[a-z0-9_]+[`\"]?\\.)?[`\"]?id[`\"]?\\s*=\\s*\\?")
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

func normalizeProjectCanonicalText(value string) string {
	value = norm.NFD.String(norm.NFKC.String(value))
	value = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, value)
	return strings.Join(strings.Fields(projectTextFolder.String(value)), " ")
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

func (project *Project) refreshAndValidateSearchFields() error {
	if len([]byte(project.Description)) > ProjectDescriptionMaxBytes {
		return ErrProjectDescriptionTooLong
	}
	project.refreshSearchFields()
	if len([]byte(project.TechStackKey)) > ProjectTechStackKeyMaxBytes {
		return ErrProjectTechStackKeyTooLong
	}
	if len([]byte(project.TagsKey)) > ProjectTagsKeyMaxBytes {
		return ErrProjectTagsKeyTooLong
	}
	if len([]byte(project.SearchText)) > ProjectSearchTextMaxBytes {
		return ErrProjectSearchTextTooLong
	}
	return nil
}

func (project *Project) BeforeSave(_ *gorm.DB) error {
	return project.refreshAndValidateSearchFields()
}

func (project *Project) BeforeUpdate(tx *gorm.DB) error {
	return validateProjectUpdate(tx)
}

func (project *Project) AfterUpdate(tx *gorm.DB) error {
	id, ok := projectUpdateID(tx)
	if !ok {
		return nil
	}
	var persisted Project
	err := tx.Unscoped().
		Select("id", "title", "summary", "description", "tech_stack", "tags").
		First(&persisted, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := persisted.refreshAndValidateSearchFields(); err != nil {
		return err
	}
	return tx.Session(&gorm.Session{NewDB: true, SkipHooks: true}).
		Unscoped().
		Model(&Project{}).
		Where("id = ?", id).
		UpdateColumns(map[string]any{
			"search_text":    persisted.SearchText,
			"tech_stack_key": persisted.TechStackKey,
			"tags_key":       persisted.TagsKey,
		}).Error
}

func validateProjectUpdate(tx *gorm.DB) error {
	id, ok := projectUpdateID(tx)
	if !ok {
		return nil
	}
	var persisted Project
	err := tx.Unscoped().
		Select("id", "title", "summary", "description", "tech_stack", "tags").
		First(&persisted, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !applyProjectUpdateValues(tx, &persisted) {
		return nil
	}
	return persisted.refreshAndValidateSearchFields()
}

func applyProjectUpdateValues(tx *gorm.DB, project *Project) bool {
	applied := false
	if values, ok := tx.Statement.Dest.(map[string]interface{}); ok {
		for key, rawValue := range values {
			value, ok := rawValue.(string)
			if !ok {
				continue
			}
			fieldName := strings.ToLower(key)
			if field := tx.Statement.Schema.LookUpField(key); field != nil {
				fieldName = field.DBName
			}
			switch fieldName {
			case "title":
				project.Title = value
			case "summary":
				project.Summary = value
			case "description":
				project.Description = value
			case "tech_stack":
				project.TechStack = value
			case "tags":
				project.Tags = value
			default:
				continue
			}
			applied = true
		}
		return applied
	}

	var updated Project
	switch value := tx.Statement.Dest.(type) {
	case Project:
		updated = value
	case *Project:
		if value == nil {
			return false
		}
		updated = *value
	default:
		return false
	}
	assign := func(current *string, value string) {
		if value != "" {
			*current = value
			applied = true
		}
	}
	assign(&project.Title, updated.Title)
	assign(&project.Summary, updated.Summary)
	assign(&project.Description, updated.Description)
	assign(&project.TechStack, updated.TechStack)
	assign(&project.Tags, updated.Tags)
	return applied
}

func projectUpdateID(tx *gorm.DB) (int, bool) {
	if project, ok := tx.Statement.Model.(*Project); ok && project.Id > 0 {
		return project.Id, true
	}
	if project, ok := tx.Statement.Dest.(*Project); ok && project.Id > 0 {
		return project.Id, true
	}
	whereClause, ok := tx.Statement.Clauses["WHERE"]
	if !ok {
		return 0, false
	}
	return projectIDFromExpression(whereClause.Expression)
}

func projectIDFromExpression(expression clause.Expression) (int, bool) {
	switch expr := expression.(type) {
	case clause.Where:
		for _, nested := range expr.Exprs {
			if id, ok := projectIDFromExpression(nested); ok {
				return id, true
			}
		}
	case clause.AndConditions:
		for _, nested := range expr.Exprs {
			if id, ok := projectIDFromExpression(nested); ok {
				return id, true
			}
		}
	case clause.OrConditions:
		for _, nested := range expr.Exprs {
			if id, ok := projectIDFromExpression(nested); ok {
				return id, true
			}
		}
	case clause.Eq:
		if isProjectIDColumn(expr.Column) {
			return projectIDFromValue(expr.Value)
		}
	case clause.IN:
		if isProjectIDColumn(expr.Column) && len(expr.Values) == 1 {
			return projectIDFromValue(expr.Values[0])
		}
	case clause.Expr:
		return projectIDFromSQLExpression(expr)
	}
	return 0, false
}

func projectIDFromSQLExpression(expression clause.Expr) (int, bool) {
	match := projectIDEqualityPattern.FindStringIndex(expression.SQL)
	if match == nil {
		return 0, false
	}
	placeholderOffset := strings.Index(expression.SQL[match[0]:match[1]], "?")
	if placeholderOffset < 0 {
		return 0, false
	}
	varIndex := strings.Count(expression.SQL[:match[0]+placeholderOffset], "?")
	if varIndex >= len(expression.Vars) {
		return 0, false
	}
	return projectIDFromValue(expression.Vars[varIndex])
}

func isProjectIDColumn(column any) bool {
	switch value := column.(type) {
	case clause.Column:
		return strings.EqualFold(value.Name, "id")
	case string:
		value = strings.Trim(value, "`\"")
		if index := strings.LastIndex(value, "."); index >= 0 {
			value = strings.Trim(value[index+1:], "`\"")
		}
		return strings.EqualFold(value, "id")
	}
	return false
}

func projectIDFromValue(value any) (int, bool) {
	switch id := value.(type) {
	case int:
		return id, id > 0
	case int8:
		return int(id), id > 0
	case int16:
		return int(id), id > 0
	case int32:
		return int(id), id > 0
	case int64:
		return int(id), id > 0
	case uint:
		return int(id), id > 0
	case uint8:
		return int(id), id > 0
	case uint16:
		return int(id), id > 0
	case uint32:
		return int(id), id > 0
	case uint64:
		return int(id), id > 0 && uint64(int(id)) == id
	}
	return 0, false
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
		Select(
			"id", "title", "summary", "cover_image_url", "tech_stack", "tags",
			"publication_status", "development_status", "like_count", "view_count",
			"created_at", "updated_at", "category_id",
		).
		Preload("Category", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "description", "sort_order")
		}).
		Order(order).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&projects).Error
	if err != nil {
		return nil, 0, err
	}
	if err := loadProjectMemberPreviews(projects); err != nil {
		return nil, 0, err
	}
	return projects, total, nil
}

func loadProjectMemberPreviews(projects []Project) error {
	if len(projects) == 0 {
		return nil
	}
	projectIDs := make([]int, 0, len(projects))
	for _, project := range projects {
		projectIDs = append(projectIDs, project.Id)
	}
	// A single correlated query keeps each project's member preview bounded
	// without N+1 queries, MySQL 8-only window functions, or UNION LIMIT syntax.
	memberTable := DB.NamingStrategy.TableName("ProjectMember")
	query := "SELECT project_members.id, project_members.project_id, project_members.name, " +
		"project_members.avatar_url, project_members.sort_order FROM " + memberTable + " AS project_members " +
		"WHERE project_members.project_id IN ? AND project_members.deleted_at IS NULL " +
		"AND (project_members.status = ? OR project_members.status = '') " +
		"AND (SELECT COUNT(*) FROM " + memberTable + " AS earlier_members " +
		"WHERE earlier_members.project_id = project_members.project_id " +
		"AND earlier_members.deleted_at IS NULL " +
		"AND (earlier_members.status = ? OR earlier_members.status = '') " +
		"AND (earlier_members.sort_order < project_members.sort_order " +
		"OR (earlier_members.sort_order = project_members.sort_order AND earlier_members.id < project_members.id))) < 3 " +
		"ORDER BY project_members.project_id ASC, project_members.sort_order ASC, project_members.id ASC"
	var members []ProjectMember
	if err := DB.Raw(
		query,
		projectIDs,
		ProjectMemberStatusAccepted,
		ProjectMemberStatusAccepted,
	).Scan(&members).Error; err != nil {
		return err
	}
	membersByProject := make(map[int][]ProjectMember, len(projects))
	for _, member := range members {
		membersByProject[member.ProjectId] = append(membersByProject[member.ProjectId], member)
	}
	for i := range projects {
		projects[i].Members = membersByProject[projects[i].Id]
	}
	return nil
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

func projectDetailQuery(db *gorm.DB, includePending bool) *gorm.DB {
	memberQuery := db
	if !includePending {
		memberQuery = memberQuery.Where(
			"status = ? OR status = ''",
			ProjectMemberStatusAccepted,
		)
	}
	return db.
		Preload("Owner", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "display_name")
		}).
		Preload("Category").
		Preload("Members", func(db *gorm.DB) *gorm.DB {
			return memberQuery.Order("sort_order ASC, id ASC")
		}).
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		})
}

func GetPublishedProject(id int) (*Project, error) {
	var project Project
	err := projectDetailQuery(DB, false).
		Where("publication_status = ?", ProjectPublicationStatusPublished).
		First(&project, id).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func GetProjectById(id int) (*Project, error) {
	var project Project
	err := projectDetailQuery(DB, false).First(&project, id).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func GetProjectByIdIncludingPending(id int) (*Project, error) {
	var project Project
	err := projectDetailQuery(DB, true).First(&project, id).Error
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
			fields := projectMigrationSearchFields(project)
			if project.SearchText == fields.searchText &&
				project.TechStackKey == fields.techStackKey &&
				project.TagsKey == fields.tagsKey {
				continue
			}
			if len([]byte(project.Description)) > ProjectDescriptionMaxBytes ||
				fields.fullSearchTextBytes > ProjectSearchTextMaxBytes {
				common.SysError(common.LogText(
					"project search migration sanitized oversized legacy project fields: project_id=%d description_bytes=%d full_search_text_bytes=%d saved_search_text_bytes=%d",
					project.Id,
					len([]byte(project.Description)),
					fields.fullSearchTextBytes,
					len([]byte(fields.searchText)),
				))
			}
			if fields.fullTechStackKeyBytes > ProjectTechStackKeyMaxBytes &&
				len([]byte(fields.techStackKey)) < fields.fullTechStackKeyBytes {
				common.SysError(common.LogText(
					"project search migration truncated oversized legacy tech stack key: project_id=%d original_bytes=%d saved_bytes=%d",
					project.Id,
					fields.fullTechStackKeyBytes,
					len([]byte(fields.techStackKey)),
				))
			}
			if fields.fullTagsKeyBytes > ProjectTagsKeyMaxBytes &&
				len([]byte(fields.tagsKey)) < fields.fullTagsKeyBytes {
				common.SysError(common.LogText(
					"project search migration truncated oversized legacy tags key: project_id=%d original_bytes=%d saved_bytes=%d",
					project.Id,
					fields.fullTagsKeyBytes,
					len([]byte(fields.tagsKey)),
				))
			}
			if err := tx.Unscoped().
				Model(&Project{}).
				Where("id = ?", project.Id).
				UpdateColumns(map[string]any{
					"search_text":    fields.searchText,
					"tech_stack_key": fields.techStackKey,
					"tags_key":       fields.tagsKey,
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
		fields := projectMigrationSearchFields(&project)
		if project.SearchText != fields.searchText ||
			project.TechStackKey != fields.techStackKey ||
			project.TagsKey != fields.tagsKey {
			return false
		}
	}
	return true
}

type projectMigrationSearchFieldValues struct {
	searchText            string
	techStackKey          string
	tagsKey               string
	fullSearchTextBytes   int
	fullTechStackKeyBytes int
	fullTagsKeyBytes      int
}

func projectMigrationSearchFields(project *Project) projectMigrationSearchFieldValues {
	searchText := projectSearchText(project)
	fullSearchTextBytes := len([]byte(searchText))
	if fullSearchTextBytes > ProjectSearchTextMaxBytes {
		searchText = truncateProjectUTF8(searchText, ProjectSearchTextMaxBytes)
	}
	techStackKey := projectTextListKey(project.TechStack)
	fullTechStackKeyBytes := len([]byte(techStackKey))
	if fullTechStackKeyBytes > ProjectTechStackKeyMaxBytes {
		techStackKey = truncateProjectTextListKey(techStackKey, ProjectTechStackKeyMaxBytes)
	}
	tagsKey := projectTextListKey(project.Tags)
	fullTagsKeyBytes := len([]byte(tagsKey))
	if fullTagsKeyBytes > ProjectTagsKeyMaxBytes {
		tagsKey = truncateProjectTextListKey(tagsKey, ProjectTagsKeyMaxBytes)
	}
	return projectMigrationSearchFieldValues{
		searchText:            searchText,
		techStackKey:          techStackKey,
		tagsKey:               tagsKey,
		fullSearchTextBytes:   fullSearchTextBytes,
		fullTechStackKeyBytes: fullTechStackKeyBytes,
		fullTagsKeyBytes:      fullTagsKeyBytes,
	}
}

func truncateProjectTextListKey(value string, maxBytes int) string {
	if len(value) <= maxBytes {
		return value
	}
	if maxBytes < 2 {
		return ""
	}
	content := strings.TrimSuffix(strings.TrimPrefix(value, ","), ",")
	content = truncateProjectUTF8(content, maxBytes-2)
	content = strings.TrimSuffix(content, ",")
	if content == "" {
		return ""
	}
	return "," + content + ","
}

func truncateProjectUTF8(value string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	if len(value) <= maxBytes {
		return value
	}
	for maxBytes > 0 && !utf8.RuneStart(value[maxBytes]) {
		maxBytes--
	}
	return value[:maxBytes]
}
