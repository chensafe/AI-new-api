package model

import (
	"errors"

	"gorm.io/gorm"
)

const (
	ProjectDescriptionMaxBytes  = 32 * 1024
	ProjectSearchTextMaxBytes   = 64*1024 - 1
	ProjectTechStackKeyMaxBytes = 64*1024 - 1
	ProjectTagsKeyMaxBytes      = 64*1024 - 1
)

var (
	ErrProjectDescriptionTooLong  = errors.New("project description is too long")
	ErrProjectSearchTextTooLong   = errors.New("project search text is too long")
	ErrProjectTechStackKeyTooLong = errors.New("project tech stack key is too long")
	ErrProjectTagsKeyTooLong      = errors.New("project tags key is too long")
)

type ProjectPublicationStatus string

const (
	ProjectPublicationStatusDraft     ProjectPublicationStatus = "draft"
	ProjectPublicationStatusPublished ProjectPublicationStatus = "published"
	ProjectPublicationStatusUnlisted  ProjectPublicationStatus = "unlisted"
)

type ProjectDevelopmentStatus string

const (
	ProjectDevelopmentStatusRecruiting ProjectDevelopmentStatus = "recruiting"
	ProjectDevelopmentStatusDeveloping ProjectDevelopmentStatus = "developing"
	ProjectDevelopmentStatusMaintained ProjectDevelopmentStatus = "maintained"
	ProjectDevelopmentStatusArchived   ProjectDevelopmentStatus = "archived"
)

type ProjectMemberStatus string

const (
	ProjectMemberStatusPending  ProjectMemberStatus = "pending"
	ProjectMemberStatusAccepted ProjectMemberStatus = "accepted"
)

type ProjectCategory struct {
	Id          int            `json:"id"`
	Name        string         `json:"name" gorm:"size:80;not null"`
	NameKey     string         `json:"-" gorm:"type:char(64);uniqueIndex:idx_project_categories_name_key"`
	Description string         `json:"description,omitempty" gorm:"type:text"`
	SortOrder   int            `json:"sort_order" gorm:"not null;default:0;index"`
	Enabled     bool           `json:"enabled" gorm:"not null"`
	CreatedAt   int64          `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   int64          `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Projects    []Project      `json:"-" gorm:"foreignKey:CategoryId"`
}

type Project struct {
	Id                int                      `json:"id"`
	OwnerId           int                      `json:"owner_id" gorm:"not null;index:idx_projects_owner_id"`
	CategoryId        int                      `json:"category_id" gorm:"index:idx_projects_category_id"`
	Title             string                   `json:"title" gorm:"size:160;not null"`
	Summary           string                   `json:"summary" gorm:"size:500;not null"`
	Description       string                   `json:"description" gorm:"type:text;not null"`
	ContributionGuide string                   `json:"contribution_guide,omitempty" gorm:"type:text"`
	CoverImageUrl     string                   `json:"cover_image_url,omitempty" gorm:"size:1024"`
	RepositoryUrl     string                   `json:"repository_url,omitempty" gorm:"size:1024"`
	DemoUrl           string                   `json:"demo_url,omitempty" gorm:"size:1024"`
	DocsUrl           string                   `json:"docs_url,omitempty" gorm:"size:1024"`
	ContactUrl        string                   `json:"contact_url,omitempty" gorm:"size:1024"`
	TechStack         string                   `json:"tech_stack,omitempty" gorm:"type:text"`
	Tags              string                   `json:"tags,omitempty" gorm:"type:text"`
	RecruitingRoles   string                   `json:"recruiting_roles,omitempty" gorm:"type:text"`
	SearchText        string                   `json:"-" gorm:"type:text"`
	TechStackKey      string                   `json:"-" gorm:"type:text"`
	TagsKey           string                   `json:"-" gorm:"type:text"`
	PublicationStatus ProjectPublicationStatus `json:"publication_status" gorm:"size:16;not null;index:idx_projects_publication_status"`
	DevelopmentStatus ProjectDevelopmentStatus `json:"development_status" gorm:"size:16;not null;index:idx_projects_development_status"`
	LikeCount         int64                    `json:"like_count" gorm:"not null;default:0"`
	ViewCount         int64                    `json:"view_count" gorm:"not null;default:0"`
	CreatedAt         int64                    `json:"created_at" gorm:"autoCreateTime;index:idx_projects_created_at"`
	UpdatedAt         int64                    `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt         gorm.DeletedAt           `json:"-" gorm:"index"`
	Owner             User                     `json:"owner,omitempty" gorm:"foreignKey:OwnerId"`
	Category          ProjectCategory          `json:"category,omitempty" gorm:"foreignKey:CategoryId"`
	Members           []ProjectMember          `json:"members,omitempty" gorm:"foreignKey:ProjectId"`
	Images            []ProjectImage           `json:"images,omitempty" gorm:"foreignKey:ProjectId"`
	Likes             []ProjectLike            `json:"likes,omitempty" gorm:"foreignKey:ProjectId"`
}

func LockProjectForUpdate(tx *gorm.DB) *gorm.DB {
	return lockForUpdate(tx)
}

func LockProjectCategoryForUpdate(tx *gorm.DB) *gorm.DB {
	return lockForUpdate(tx)
}

func LockProjectMemberForUpdate(tx *gorm.DB) *gorm.DB {
	return lockForUpdate(tx)
}

type ProjectMember struct {
	Id         int                 `json:"id"`
	ProjectId  int                 `json:"project_id" gorm:"not null;index:idx_project_members_project_id"`
	UserId     int                 `json:"user_id,omitempty" gorm:"index:idx_project_members_user_id"`
	Status     ProjectMemberStatus `json:"status,omitempty" gorm:"size:16;index:idx_project_members_status"`
	Name       string              `json:"name" gorm:"size:80;not null"`
	StudentId  string              `json:"student_id,omitempty" gorm:"size:64"`
	Role       string              `json:"role" gorm:"size:80;not null"`
	AvatarUrl  string              `json:"avatar_url,omitempty" gorm:"size:1024"`
	ProfileUrl string              `json:"profile_url,omitempty" gorm:"size:1024"`
	SortOrder  int                 `json:"sort_order" gorm:"not null;default:0"`
	CreatedAt  int64               `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  int64               `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt  gorm.DeletedAt      `json:"-" gorm:"index"`
}

type ProjectInvitation struct {
	Id             int    `json:"id"`
	ProjectId      int    `json:"project_id"`
	ProjectTitle   string `json:"project_title"`
	ProjectSummary string `json:"project_summary"`
	OwnerId        int    `json:"owner_id"`
	OwnerName      string `json:"owner_name"`
	Role           string `json:"role"`
	CreatedAt      int64  `json:"created_at"`
}

type ProjectImage struct {
	Id        int            `json:"id"`
	ProjectId int            `json:"project_id" gorm:"not null;index:idx_project_images_project_id"`
	Url       string         `json:"url" gorm:"size:1024;not null"`
	SortOrder int            `json:"sort_order" gorm:"not null;default:0"`
	CreatedAt int64          `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt int64          `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type ProjectImageUploadStatus string

const (
	ProjectImageUploadStatusPending  ProjectImageUploadStatus = "pending"
	ProjectImageUploadStatusAttached ProjectImageUploadStatus = "attached"
	ProjectImageUploadStatusDeleting ProjectImageUploadStatus = "deleting"
)

type ProjectImageUpload struct {
	Id         int                      `json:"id"`
	UploaderId int                      `json:"uploader_id" gorm:"not null;index:idx_project_image_uploads_uploader_id"`
	Filename   string                   `json:"filename" gorm:"size:80;not null;uniqueIndex:idx_project_image_uploads_filename"`
	Size       int64                    `json:"size" gorm:"not null"`
	MimeType   string                   `json:"mime_type" gorm:"size:64;not null"`
	Width      int                      `json:"width" gorm:"not null"`
	Height     int                      `json:"height" gorm:"not null"`
	Status     ProjectImageUploadStatus `json:"status" gorm:"size:16;not null;index:idx_project_image_uploads_status"`
	CreatedAt  int64                    `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  int64                    `json:"updated_at" gorm:"autoUpdateTime"`
}

type ProjectLike struct {
	Id        int            `json:"id"`
	ProjectId int            `json:"project_id" gorm:"not null;uniqueIndex:idx_project_likes_project_user,priority:1"`
	UserId    int            `json:"user_id" gorm:"not null;uniqueIndex:idx_project_likes_project_user,priority:2"`
	CreatedAt int64          `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt int64          `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}
