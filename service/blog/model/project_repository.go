package repository

import (
	"context"

	blogentity "sitehub/service/blog/model/entity"
)

type ProjectListQuery struct {
	Keyword  string
	Category string
	Status   string
	Sort     string
	Page     int
	PageSize int
}

type ProjectRepository interface {
	WithContext(context.Context) ProjectRepository
	WithTransaction(func(ProjectRepository) error) error
	ListPublic(ProjectListQuery) ([]*blogentity.ProjectColumn, int64, error)
	GetPublicBySlug(string) (*blogentity.ProjectColumn, error)
	ListAdmin(ProjectListQuery) ([]*blogentity.ProjectColumn, int64, error)
	GetByID(uint64) (*blogentity.ProjectColumn, error)
	SaveColumn(*blogentity.ProjectColumn) error
	SaveStage(*blogentity.ProjectStage) error
	SaveChapter(*blogentity.ProjectChapter) error
	ArticleExists(uint64) (bool, error)
	DeleteStages(uint64) error
	Delete(uint64) error
}
