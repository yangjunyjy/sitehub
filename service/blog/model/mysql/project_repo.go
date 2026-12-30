package mysql

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"sitehub/common/errorx"
	"sitehub/common/pkg/dberror"
	"sitehub/service/blog/domain"
	repository "sitehub/service/blog/model"
	"sitehub/service/blog/model/entity"
)

type ProjectRepositoryImpl struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) repository.ProjectRepository {
	return &ProjectRepositoryImpl{db: db}
}

func (r *ProjectRepositoryImpl) WithContext(ctx context.Context) repository.ProjectRepository {
	return &ProjectRepositoryImpl{db: r.db.WithContext(ctx)}
}

func (r *ProjectRepositoryImpl) WithTransaction(fn func(repository.ProjectRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(&ProjectRepositoryImpl{db: tx})
	})
}

// The same visibility predicate is used for the count and the directory.
// An article can retain a snapshot after it has been withdrawn or trashed.
func (r *ProjectRepositoryImpl) chapters(public bool) *gorm.DB {
	join := "LEFT JOIN "
	if public {
		join = "JOIN "
	}
	return r.db.Table("project_chapters c").
		Joins(join + "articles a ON a.id = c.article_id AND a.deleted_at IS NULL").
		Joins(join + "article_publications p ON p.article_id = a.id AND a.status = 1")
}

func (r *ProjectRepositoryImpl) List(input domain.ProjectListQuery, public bool) ([]repository.ProjectListItem, int64, error) {
	q := r.db.Model(&entity.ProjectColumn{})
	if public {
		q = q.Where("publication_status = ?", "published")
	} else if input.PublicationStatus != "" {
		q = q.Where("publication_status = ?", input.PublicationStatus)
	}
	if input.Keyword != "" {
		like := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(input.Keyword) + "%"
		q = q.Where("title LIKE ? ESCAPE '!' OR summary LIKE ? ESCAPE '!' OR category LIKE ? ESCAPE '!' OR tags LIKE ? ESCAPE '!' OR author_name LIKE ? ESCAPE '!' OR slug LIKE ? ESCAPE '!'", like, like, like, like, like, like)
	}
	if input.Category != "" {
		q = q.Where("category = ?", input.Category)
	}
	if input.Status != "" {
		q = q.Where("status = ?", input.Status)
	}
	if input.Tag != "" {
		// Match a JSON array element, so Go and GoLand remain separate topics.
		if r.db.Dialector.Name() == "sqlite" {
			q = q.Where("EXISTS (SELECT 1 FROM json_each(CASE WHEN json_valid(tags) THEN tags ELSE '[]' END) WHERE value = ?)", input.Tag)
		} else {
			q = q.Where("JSON_CONTAINS(IF(JSON_VALID(tags), tags, '[]'), JSON_QUOTE(?))", input.Tag)
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	order := "featured DESC, sort_order ASC, updated_at DESC, id DESC"
	switch input.Sort {
	case "latest":
		order = "updated_at DESC, id DESC"
	case "oldest":
		order = "updated_at ASC, id ASC"
	}
	// Project cards never load article bodies, snapshots or the full stage tree.
	stages := r.db.Model(&entity.ProjectStage{}).Select("COUNT(*)").Where("project_id = project_columns.id")
	chapters := r.chapters(public).Select("COUNT(*)").Where("c.project_id = project_columns.id")
	var rows []repository.ProjectListItem
	err := q.Select(`id, version, title, slug, cover, summary, category, status, progress, tags, featured,
		publication_status, author_id, author_name, updated_at, sort_order, demo_url, repo_url,
		(?) AS stage_count, (?) AS article_count`, stages, chapters).
		Order(order).Offset((input.Page - 1) * input.PageSize).Limit(input.PageSize).Find(&rows).Error
	return rows, total, err
}

func (r *ProjectRepositoryImpl) PublicFacets() ([]repository.ProjectFacet, error) {
	var rows []repository.ProjectFacet
	err := r.db.Model(&entity.ProjectColumn{}).Select("category, tags").Where("publication_status = ?", "published").Find(&rows).Error
	return rows, err
}

func (r *ProjectRepositoryImpl) column(q *gorm.DB, lock bool) (*entity.ProjectColumn, error) {
	var row entity.ProjectColumn
	if lock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := q.Preload("Stages", func(db *gorm.DB) *gorm.DB {
		// Avoid opening a repeatable-read snapshot before the article locks are acquired.
		if lock {
			db = db.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		return db.Order("sort_order ASC, id ASC")
	}).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &errorx.PublicError{Kind: errorx.NotFound, Message: "专栏不存在或未发布", Cause: err}
	}
	return &row, err
}

func (r *ProjectRepositoryImpl) GetPublicBySlug(slug string) (*entity.ProjectColumn, error) {
	return r.column(r.db.Where("slug = ? AND publication_status = ?", slug, "published"), false)
}

func (r *ProjectRepositoryImpl) GetByID(id uint64) (*entity.ProjectColumn, error) {
	return r.column(r.db.Where("id = ?", id), false)
}

func (r *ProjectRepositoryImpl) LockColumn(id uint64) (*entity.ProjectColumn, error) {
	return r.column(r.db.Where("id = ?", id), true)
}

func (r *ProjectRepositoryImpl) Chapters(projectID uint64, public, canReadDrafts bool) ([]repository.ProjectChapterRow, error) {
	// Only the publication owns the reader-facing title, summary, date and reading time.
	title := "p.title"
	if !public && canReadDrafts {
		title = "COALESCE(p.title, a.title)"
	}
	summary := "JSON_UNQUOTE(JSON_EXTRACT(p.payload, '$.summary'))"
	length := "CHAR_LENGTH(p.content)"
	if r.db.Dialector.Name() == "sqlite" {
		summary = "json_extract(p.payload, '$.summary')"
		length = "length(p.content)"
	}
	fields := `c.stage_id, c.article_id, c.required, a.id IS NULL AS unavailable,
		p.article_id IS NOT NULL AS published, p.published_at, ` + title + " AS title, " +
		summary + " AS summary, " + length + " AS characters"
	var rows []repository.ProjectChapterRow
	err := r.chapters(public).Select(fields).Where("c.project_id = ?", projectID).
		Order("c.stage_id, c.sort_order, c.id").Find(&rows).Error
	return rows, err
}

// Use the same article row locks as the publishing and trash workflows.
func (r *ProjectRepositoryImpl) LockArticles(ids []uint64) ([]uint64, error) {
	var found []uint64
	if len(ids) == 0 {
		return found, nil
	}
	err := r.db.Model(&entity.Article{}).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id IN ? AND deleted_at IS NULL", ids).Order("id").Pluck("id", &found).Error
	return found, err
}

func (r *ProjectRepositoryImpl) LinkedArticles(id uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.Model(&entity.ProjectChapter{}).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("project_id = ?", id).Pluck("article_id", &ids).Error
	return ids, err
}

func (r *ProjectRepositoryImpl) SaveColumn(row *entity.ProjectColumn) error {
	q := r.db.Omit(clause.Associations)
	if row.ID == 0 {
		q = q.Create(row)
	} else {
		q = q.Model(row).Select("*").Where("version = ?", row.Version-1).Updates(row)
	}
	if dberror.IsDuplicate(q.Error) {
		return &errorx.PublicError{Kind: errorx.Conflict, Message: "专栏 URL 标识已被使用，请换一个标识", Cause: q.Error}
	}
	if q.Error == nil && q.RowsAffected != 1 {
		return errorx.Conflicting("专栏已变更，请刷新后重试")
	}
	return q.Error
}

func (r *ProjectRepositoryImpl) SaveStage(row *entity.ProjectStage) error {
	if row.ID == 0 {
		return r.db.Create(row).Error
	}
	return r.db.Model(row).Where("project_id = ?", row.ProjectID).
		Select("title", "description", "sort_order", "updated_at").Updates(row).Error
}

func (r *ProjectRepositoryImpl) InsertChapters(rows []entity.ProjectChapter) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.CreateInBatches(rows, 100).Error
}

func (r *ProjectRepositoryImpl) DeleteChapters(id uint64) error {
	return r.db.Where("project_id = ?", id).Delete(&entity.ProjectChapter{}).Error
}

func (r *ProjectRepositoryImpl) DeleteStagesExcept(id uint64, keep []uint64) error {
	q := r.db.Where("project_id = ?", id)
	if len(keep) > 0 {
		q = q.Where("id NOT IN ?", keep)
	}
	return q.Delete(&entity.ProjectStage{}).Error
}

func (r *ProjectRepositoryImpl) DeleteColumn(id uint64) error {
	q := r.db.Delete(&entity.ProjectColumn{}, id)
	if q.Error == nil && q.RowsAffected != 1 {
		return errorx.Conflicting("专栏已变更，请刷新后重试")
	}
	return q.Error
}
