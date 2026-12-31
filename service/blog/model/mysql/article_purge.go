package mysql

import (
	"slices"
	"strconv"

	"gorm.io/gorm"

	"sitehub/service/blog/domain"
	repository "sitehub/service/blog/model"
	"sitehub/service/blog/model/entity"
)

// The existing operation table identifies its article only inside the JSON
// result. Scan it once per batch, after identifying the trashed versions.
// A trashed article cannot gain a new revision without changing its version.
func (r *ArticleRepositoryImpl) PreparePurge(ids []uint64) (map[uint64]*repository.ArticlePurgeSnapshot, error) {
	var rows []entity.Article
	if err := r.db.Select("id", "version").Where("id IN ? AND deleted_at IS NOT NULL", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	snapshots := make(map[uint64]*repository.ArticlePurgeSnapshot, len(rows))
	if len(rows) == 0 {
		return snapshots, nil
	}
	keys := make([]string, 0, len(rows))
	for _, row := range rows {
		snapshots[row.ID] = &repository.ArticlePurgeSnapshot{Version: row.Version}
		keys = append(keys, strconv.FormatUint(row.ID, 10))
	}
	// Compare text to avoid losing precision for IDs larger than 2^53.
	articleID := "CASE WHEN JSON_VALID(result) THEN JSON_UNQUOTE(JSON_EXTRACT(result, '$.id')) END"
	if r.db.Dialector.Name() == "sqlite" {
		articleID = "CASE WHEN json_valid(result) THEN CAST(json_extract(result, '$.id') AS TEXT) END"
	}
	var ops []struct{ ID, ArticleID uint64 }
	err := r.db.Model(&entity.ArticleOperation{}).Select("id, "+articleID+" AS article_id").
		Where(articleID+" IN ?", keys).Find(&ops).Error
	if err != nil {
		return nil, err
	}
	for _, op := range ops {
		snapshot := snapshots[op.ArticleID]
		snapshot.OperationIDs = append(snapshot.OperationIDs, op.ID)
	}
	return snapshots, nil
}

// The caller has checked the version and holds the article lock in this transaction.
func (r *ArticleRepositoryImpl) PurgeTrashedArticle(id, actor uint64, snapshot repository.ArticlePurgeSnapshot) error {
	// Invalidate open project editors when this removes one of their chapters.
	projects := r.db.Model(&entity.ProjectChapter{}).Select("project_id").Where("article_id = ?", id)
	if err := r.db.Model(&entity.ProjectColumn{}).Where("id IN (?)", projects).
		Updates(map[string]any{"version": gorm.Expr("version + 1"), "updated_by": actor}).Error; err != nil {
		return err
	}
	// Keep shared labels, folders and files. Normal asset cleanup retires only
	// files that have no remaining references in any article or revision.
	for _, table := range []any{
		&entity.ProjectChapter{}, &entity.GuestMessage{}, &entity.ArticleLike{}, &entity.ArticleFavorite{},
		&entity.ArticleView{}, &entity.ArticleTag{}, &entity.ArticlePublicationTag{}, &entity.ArticlePublication{},
		&entity.ArticleAssetReference{}, &entity.ArticleRevision{},
	} {
		if err := r.db.Where("article_id = ?", id).Delete(table).Error; err != nil {
			return err
		}
	}
	for chunk := range slices.Chunk(snapshot.OperationIDs, 500) {
		if err := r.db.Model(&entity.ArticleOperation{}).Where("id IN ?", chunk).UpdateColumn("result", "").Error; err != nil {
			return err
		}
	}
	write := r.db.Where("id = ? AND version = ? AND deleted_at IS NOT NULL", id, snapshot.Version).Delete(&entity.Article{})
	if write.Error != nil {
		return write.Error
	}
	if write.RowsAffected != 1 {
		return domain.ErrArticleConflict
	}
	return nil
}
