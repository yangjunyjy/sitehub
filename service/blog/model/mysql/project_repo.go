package mysql

import (
	"context"
	"strings"

	blogrepository "sitehub/service/blog/model"
	blogentity "sitehub/service/blog/model/entity"

	"gorm.io/gorm"
)

type ProjectRepositoryImpl struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) blogrepository.ProjectRepository {
	return &ProjectRepositoryImpl{db: db}
}

func (r *ProjectRepositoryImpl) WithContext(ctx context.Context) blogrepository.ProjectRepository {
	return &ProjectRepositoryImpl{db: r.db.WithContext(ctx)}
}

func (r *ProjectRepositoryImpl) WithTransaction(fn func(blogrepository.ProjectRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(&ProjectRepositoryImpl{db: tx})
	})
}

func (r *ProjectRepositoryImpl) publicQuery() *gorm.DB {
	return r.db.
		Where("publication_status = ?", "published").
		Preload("Stages", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Preload("Stages.Chapters", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Preload("Stages.Chapters.Article", func(db *gorm.DB) *gorm.DB {
			return db.Joins("JOIN article_publications ap ON ap.article_id = articles.id").Where("articles.status = ? AND articles.deleted_at IS NULL", 1)
		})
}

func (r *ProjectRepositoryImpl) ListPublic(input blogrepository.ProjectListQuery) ([]*blogentity.ProjectColumn, int64, error) {
	page := input.Page
	if page < 1 {
		page = 1
	}
	pageSize := input.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	query := r.publicQuery().Model(&blogentity.ProjectColumn{})
	if keyword := strings.TrimSpace(input.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title LIKE ? OR summary LIKE ? OR category LIKE ? OR tags LIKE ?", like, like, like, like)
	}
	if category := strings.TrimSpace(input.Category); category != "" {
		query = query.Where("category = ?", category)
	}
	if status := strings.TrimSpace(input.Status); status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	order := "updated_at DESC, id DESC"
	if input.Sort == "oldest" {
		order = "updated_at ASC, id ASC"
	}
	var items []*blogentity.ProjectColumn
	if err := query.Order(order).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *ProjectRepositoryImpl) GetPublicBySlug(slug string) (*blogentity.ProjectColumn, error) {
	var project blogentity.ProjectColumn
	err := r.publicQuery().Where("slug = ?", strings.TrimSpace(slug)).First(&project).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepositoryImpl) adminQuery() *gorm.DB {
	return r.db.
		Preload("Stages", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Preload("Stages.Chapters", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Preload("Stages.Chapters.Article")
}

func (r *ProjectRepositoryImpl) ListAdmin(input blogrepository.ProjectListQuery) ([]*blogentity.ProjectColumn, int64, error) {
	page := input.Page
	if page < 1 {
		page = 1
	}
	pageSize := input.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	query := r.adminQuery().Model(&blogentity.ProjectColumn{})
	if keyword := strings.TrimSpace(input.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title LIKE ? OR summary LIKE ? OR category LIKE ? OR tags LIKE ?", like, like, like, like)
	}
	if status := strings.TrimSpace(input.Status); status != "" {
		query = query.Where("status = ?", status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	order := "updated_at DESC, id DESC"
	if input.Sort == "oldest" {
		order = "updated_at ASC, id ASC"
	}
	var items []*blogentity.ProjectColumn
	if err := query.Order(order).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *ProjectRepositoryImpl) GetByID(id uint64) (*blogentity.ProjectColumn, error) {
	var project blogentity.ProjectColumn
	if err := r.adminQuery().First(&project, id).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepositoryImpl) SaveColumn(project *blogentity.ProjectColumn) error {
	return r.db.Save(project).Error
}

func (r *ProjectRepositoryImpl) SaveStage(stage *blogentity.ProjectStage) error {
	return r.db.Create(stage).Error
}

func (r *ProjectRepositoryImpl) SaveChapter(chapter *blogentity.ProjectChapter) error {
	return r.db.Create(chapter).Error
}

func (r *ProjectRepositoryImpl) ArticleExists(articleID uint64) (bool, error) {
	var count int64
	err := r.db.Model(&blogentity.Article{}).Where("id = ? AND deleted_at IS NULL", articleID).Count(&count).Error
	return count > 0, err
}

func (r *ProjectRepositoryImpl) DeleteStages(projectID uint64) error {
	if err := r.db.Where("project_id = ?", projectID).Delete(&blogentity.ProjectChapter{}).Error; err != nil {
		return err
	}
	return r.db.Where("project_id = ?", projectID).Delete(&blogentity.ProjectStage{}).Error
}

func (r *ProjectRepositoryImpl) Delete(id uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		repo := &ProjectRepositoryImpl{db: tx}
		if err := repo.DeleteStages(id); err != nil {
			return err
		}
		return tx.Delete(&blogentity.ProjectColumn{}, id).Error
	})
}
