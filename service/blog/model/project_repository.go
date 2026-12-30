package repository

import (
	"context"
	"time"

	"sitehub/service/blog/domain"
	"sitehub/service/blog/model/entity"
)

type ProjectListItem struct {
	entity.ProjectColumn
	StageCount, ArticleCount int
}

type ProjectFacet struct {
	Category, Tags string
}

type ProjectChapterRow struct {
	StageID, ArticleID               uint64
	Required, Published, Unavailable bool
	Title, Summary                   string
	Characters                       int
	PublishedAt                      *time.Time
}

type ProjectRepository interface {
	WithContext(context.Context) ProjectRepository
	WithTransaction(func(ProjectRepository) error) error
	List(domain.ProjectListQuery, bool) ([]ProjectListItem, int64, error)
	PublicFacets() ([]ProjectFacet, error)
	GetPublicBySlug(string) (*entity.ProjectColumn, error)
	GetByID(uint64) (*entity.ProjectColumn, error)
	Chapters(projectID uint64, public, canReadDrafts bool) ([]ProjectChapterRow, error)

	LockColumn(uint64) (*entity.ProjectColumn, error)
	LockArticles([]uint64) ([]uint64, error)
	LinkedArticles(uint64) ([]uint64, error)
	SaveColumn(*entity.ProjectColumn) error
	SaveStage(*entity.ProjectStage) error
	InsertChapters([]entity.ProjectChapter) error
	DeleteChapters(uint64) error
	DeleteStagesExcept(uint64, []uint64) error
	DeleteColumn(uint64) error
}
