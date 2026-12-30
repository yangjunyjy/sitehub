package entity

import "time"

// ProjectColumn represents a public project-based article collection.
type ProjectColumn struct {
	ID                uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Version           uint64         `gorm:"not null;default:1" json:"version"`
	SortOrder         int            `gorm:"not null;default:0" json:"sortOrder"`
	DemoURL           string         `gorm:"type:text" json:"demoUrl"`
	RepoURL           string         `gorm:"type:text" json:"repoUrl"`
	Title             string         `gorm:"size:200;not null" json:"title"`
	Slug              string         `gorm:"size:200;not null;uniqueIndex" json:"slug"`
	Cover             string         `gorm:"type:text" json:"cover"`
	Summary           string         `gorm:"type:text" json:"summary"`
	Description       string         `gorm:"type:text" json:"description"`
	Category          string         `gorm:"size:50;index" json:"category"`
	Status            string         `gorm:"size:30;index" json:"status"`
	Progress          uint8          `gorm:"not null;default:0" json:"progress"`
	Tags              string         `gorm:"type:text" json:"tags"`
	Featured          bool           `gorm:"not null;default:false;index" json:"featured"`
	PublicationStatus string         `gorm:"size:20;not null;default:draft;index" json:"publication_status"`
	AuthorID          uint64         `gorm:"index" json:"author_id"`
	AuthorName        string         `gorm:"size:100" json:"author_name"`
	CreatedBy         uint64         `json:"created_by"`
	UpdatedBy         uint64         `json:"updated_by"`
	CreatedAt         time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	Stages            []ProjectStage `gorm:"foreignKey:ProjectID;references:ID" json:"stages,omitempty"`
}

func (ProjectColumn) TableName() string { return "project_columns" }

type ProjectStage struct {
	ID          uint64           `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID   uint64           `gorm:"not null;index:idx_project_stage,priority:1" json:"project_id"`
	Title       string           `gorm:"size:200;not null" json:"title"`
	Description string           `gorm:"type:text" json:"description"`
	SortOrder   int              `gorm:"not null;default:0;index:idx_project_stage,priority:2" json:"sort_order"`
	CreatedAt   time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
	Chapters    []ProjectChapter `gorm:"foreignKey:StageID;references:ID" json:"articles,omitempty"`
}

func (ProjectStage) TableName() string { return "project_stages" }

type ProjectChapter struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID uint64    `gorm:"not null;index:idx_project_chapter_project,priority:1;uniqueIndex:uk_project_article,priority:1" json:"project_id"`
	StageID   uint64    `gorm:"not null;index:idx_project_chapter_stage,priority:1" json:"stage_id"`
	ArticleID uint64    `gorm:"not null;index:idx_project_chapter_article;uniqueIndex:uk_project_article,priority:2" json:"article_id"`
	SortOrder int       `gorm:"not null;default:0;index:idx_project_chapter_project,priority:2;index:idx_project_chapter_stage,priority:2" json:"sort_order"`
	Required  bool      `gorm:"not null;default:false" json:"required"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	Article   *Article  `gorm:"foreignKey:ArticleID;references:ID" json:"article,omitempty"`
}

func (ProjectChapter) TableName() string { return "project_chapters" }
