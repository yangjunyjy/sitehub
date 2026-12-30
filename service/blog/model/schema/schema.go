package schema

import (
	"encoding/json"
	"strings"

	"gorm.io/gorm"

	"sitehub/service/blog/model/entity"
)

// Apply creates only this service's schema. It is invoked by the explicit bootstrap tool.
func Apply(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&entity.Article{}, &entity.Category{}, &entity.Tag{}, &entity.ArticleTag{}, &entity.ArticleView{},
		&entity.ArticleRevision{}, &entity.ArticleOperation{}, &entity.ArticlePublication{}, &entity.ArticlePublicationTag{},
		&entity.ArticleAsset{}, &entity.ArticleAssetReference{}, &entity.FriendLink{}, &entity.GuestMessage{},
		&entity.AuthorProfile{}, &entity.ArticleLike{}, &entity.ArticleFavorite{}, &entity.FavoriteFolder{},
		&entity.ProjectColumn{}, &entity.ProjectStage{}, &entity.ProjectChapter{},
	); err != nil {
		return err
	}
	return migrateProjectTags(db)
}

// Normalize the legacy comma-separated format once, so the exact tag filter
// and the tags displayed in the directory use the same array representation.
func migrateProjectTags(db *gorm.DB) error {
	var rows []entity.ProjectColumn
	return db.Select("id", "tags").Where("tags IS NOT NULL AND tags <> ''").
		FindInBatches(&rows, 100, func(tx *gorm.DB, _ int) error {
			for _, row := range rows {
				var tags []string
				if json.Unmarshal([]byte(row.Tags), &tags) == nil {
					continue
				}
				tags = []string{}
				for _, part := range strings.Split(row.Tags, ",") {
					if tag := strings.TrimSpace(part); tag != "" {
						tags = append(tags, tag)
					}
				}
				data, err := json.Marshal(tags)
				if err != nil {
					return err
				}
				if err := tx.Model(&entity.ProjectColumn{}).Where("id = ? AND tags = ?", row.ID, row.Tags).
					UpdateColumn("tags", string(data)).Error; err != nil {
					return err
				}
			}
			return nil
		}).Error
}
