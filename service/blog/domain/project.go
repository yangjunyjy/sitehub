package domain

import (
	"errors"
	"time"
)

var ErrProjectForbidden = errors.New("没有执行该专栏操作的权限")

type ProjectActor struct {
	ID                                                        uint64
	CanRead, CanCreate, CanUpdate, CanDelete, CanReadArticles bool
}

type ProjectListQuery struct {
	PublicationStatus string
	Tag               string
	Keyword           string
	Category          string
	Status            string
	Sort              string
	Page              int
	PageSize          int
}

type ProjectAuthor struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type ProjectArticleView struct {
	Required    bool       `json:"required"`
	Published   bool       `json:"published"`
	Unavailable bool       `json:"unavailable,omitempty"`
	ID          uint64     `json:"id"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	ReadingTime int        `json:"readingTime"`
	PublishedAt *time.Time `json:"publishedAt"`
}

type ProjectStageView struct {
	ID          uint64               `json:"id"`
	Title       string               `json:"title"`
	Description string               `json:"description"`
	Articles    []ProjectArticleView `json:"articles"`
}

type ProjectView struct {
	Version           uint64             `json:"version,omitempty"`
	SortOrder         int                `json:"sortOrder"`
	DemoURL           string             `json:"demoUrl"`
	RepoURL           string             `json:"repoUrl"`
	ID                uint64             `json:"id"`
	Slug              string             `json:"slug"`
	Title             string             `json:"title"`
	Cover             string             `json:"cover"`
	Summary           string             `json:"summary"`
	Description       string             `json:"description"`
	Category          string             `json:"category"`
	Status            string             `json:"status"`
	Progress          uint8              `json:"progress"`
	Tags              []string           `json:"tags"`
	Featured          bool               `json:"featured"`
	PublicationStatus string             `json:"publicationStatus"`
	UpdatedAt         time.Time          `json:"updatedAt"`
	Author            *ProjectAuthor     `json:"author"`
	ArticleCount      int                `json:"articleCount"`
	StageCount        int                `json:"stageCount"`
	Stages            []ProjectStageView `json:"stages"`
}

type ProjectCategory struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type ProjectPage struct {
	Categories []ProjectCategory `json:"categories"`
	Tags       []string          `json:"tags"`
	Items      []ProjectView     `json:"items"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"pageSize"`
}

type ProjectChapterInput struct {
	ArticleID uint64 `json:"articleId"`
	SortOrder int    `json:"sortOrder"`
	Required  bool   `json:"required"`
}

type ProjectStageInput struct {
	ID          uint64                `json:"id"`
	Title       string                `json:"title"`
	Description string                `json:"description"`
	SortOrder   int                   `json:"sortOrder"`
	Articles    []ProjectChapterInput `json:"articles"`
}

type SaveProjectCommand struct {
	Version           *uint64             `json:"version"`
	SortOrder         int                 `json:"sortOrder"`
	DemoURL           string              `json:"demoUrl"`
	RepoURL           string              `json:"repoUrl"`
	ID                uint64              `json:"id"`
	Title             string              `json:"title"`
	Slug              string              `json:"slug"`
	Cover             string              `json:"cover"`
	Summary           string              `json:"summary"`
	Description       string              `json:"description"`
	Category          string              `json:"category"`
	Status            string              `json:"status"`
	Progress          uint8               `json:"progress"`
	Tags              []string            `json:"tags"`
	Featured          bool                `json:"featured"`
	PublicationStatus string              `json:"publicationStatus"`
	AuthorName        string              `json:"authorName"`
	Stages            []ProjectStageInput `json:"stages"`
}
