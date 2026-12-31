package api_test

import (
	"fmt"
	"strings"
	"testing"

	"sitehub/service/blog/model/entity"
)

const batchActionPath = "admin/articles/batch-action"

func TestBatchArticleTrashRestore(t *testing.T) {
	api := newBlogAPI(t, articleAuth{})
	api.articles()
	for id := uint64(1); id <= 3; id++ {
		if err := api.db.Create(&entity.ArticleRevision{ArticleID: id, Version: 1, Payload: "{}"}).Error; err != nil {
			t.Fatal(err)
		}
	}
	remove := `{"action":"delete","items":[
		{"id":1,"version":1,"requestID":"delete-001"},
		{"id":2,"version":8,"requestID":"delete-002"},
		{"id":3,"version":1,"requestID":"delete-003"}]}`
	api.request("POST", batchActionPath, "", remove, 401)
	api.request("POST", batchActionPath, "creator", remove, 403)
	for _, invalid := range []string{
		strings.Replace(remove, "delete", "publish", 1),
		strings.Replace(remove, `"id":1`, `"id":2`, 1),
		strings.Replace(remove, `"id":1`, `"id":0`, 1),
		strings.Replace(remove, `"version":1`, `"version":0`, 1),
		strings.Replace(remove, "delete-003", "delete-001", 1),
		`{"action":"purge","items":[]}`,
		`{"action":"purge","all":true}`,
		`{"action":"delete","items":[` + strings.Repeat("{},", 50) + `{}]}`,
	} {
		api.request("POST", batchActionPath, "deleter", invalid, 400)
	}
	first := api.request("POST", batchActionPath, "deleter", remove, 200,
		`"id":"1","message":""`, `"id":"2","message":"文章已被其他操作修改`, `"id":"3","message":""`)
	if retry := api.request("POST", batchActionPath, "deleter", remove, 200); retry != first {
		t.Fatalf("retry changed result: %s", retry)
	}
	restore := `{"action":"restore","items":[
		{"id":1,"version":2,"requestID":"restore-001"},
		{"id":2,"version":1,"requestID":"restore-002"}]}`
	api.request("POST", batchActionPath, "deleter", restore, 200, `"id":"1","message":""`, "当前文章状态不允许")
	check := `{"action":"purge","items":[
		{"id":1,"version":3,"requestID":"purge-001"},
		{"id":2,"version":1,"requestID":"purge-002"},
		{"id":3,"version":1,"requestID":"purge-003"}]}`
	api.request("POST", batchActionPath, "deleter", check, 200, "当前文章状态不允许", "文章已被其他操作修改")
	var rows []entity.Article
	if err := api.db.Order("id").Find(&rows).Error; err != nil || len(rows) != 3 {
		t.Fatalf("unexpected purge: %v, %v", rows, err)
	}
	if rows[0].Status != 0 || rows[0].DeletedAt != nil || rows[0].Version != 3 ||
		rows[1].DeletedAt != nil || rows[1].Version != 1 || rows[2].DeletedAt == nil || rows[2].Version != 2 {
		t.Fatalf("wrong restored or trashed state: %+v", rows)
	}
}

func TestPurgeRemovesOnlyOwnedRecordsAndBlocksReplay(t *testing.T) {
	api := newBlogAPI(t, articleAuth{})
	insert := func(records ...any) {
		t.Helper()
		for _, record := range records {
			if err := api.db.Create(record).Error; err != nil {
				t.Fatal(err)
			}
		}
	}
	const asset = "00000000-0000-0000-0000-000000000007"
	insert(&entity.ArticleAsset{ID: asset, Location: "shared", OwnerID: 7}, &entity.Tag{ID: 1, Slug: "go", Name: "Go"},
		&entity.GuestMessage{Content: "留言板"}, &entity.FavoriteFolder{ID: 1, MemberID: 8, Name: "收藏"},
		&entity.ProjectColumn{ID: 1, Slug: "book", Title: "专栏"}, &entity.ProjectStage{ID: 1, ProjectID: 1, Title: "阶段"})
	creation := `{"items":[
		{"requestID":"create-001","input":{"title":"清理","content":"hidden-text /v1/blog/assets?id=` + asset + `","tag_ids":[1]}},
		{"requestID":"create-002","input":{"title":"保留","content":"keep-text /v1/blog/assets?id=` + asset + `","tag_ids":[1]}}]}`
	api.request("POST", importPath, "creator", creation, 200, `"id":"1"`, `"id":"2"`)
	for _, id := range []uint64{1, 2} {
		insert(&entity.ArticlePublication{ArticleID: id}, &entity.ArticlePublicationTag{ArticleID: id, TagID: 1},
			&entity.ProjectChapter{ProjectID: 1, StageID: 1, ArticleID: id}, &entity.ArticleView{ArticleID: id},
			&entity.GuestMessage{ArticleID: id, Content: "文章评论"}, &entity.ArticleLike{ArticleID: id, MemberID: 8},
			&entity.ArticleFavorite{ArticleID: id, MemberID: 8, FolderID: 1})
	}
	remove := `{"action":"delete","items":[{"id":1,"version":1,"requestID":"trash-001"}]}`
	api.request("POST", batchActionPath, "deleter", remove, 200, `"message":""`)
	purge := `{"action":"purge","items":[{"id":1,"version":2,"requestID":"purge-001"}]}`
	if err := api.db.Exec(`CREATE TRIGGER block_purge BEFORE DELETE ON articles BEGIN SELECT RAISE(ABORT, 'private failure'); END`).Error; err != nil {
		t.Fatal(err)
	}
	api.request("POST", batchActionPath, "deleter", purge, 200, "操作失败，请刷新后重试")
	if err := api.db.Exec("DROP TRIGGER block_purge").Error; err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"article_revisions", "project_chapters", "article_asset_references", "article_publications"} {
		var count int64
		if err := api.db.Table(table).Where("article_id = 1").Count(&count).Error; err != nil || count < 1 {
			t.Fatalf("did not roll back %s: count=%d err=%v", table, count, err)
		}
	}
	for i := 0; i < 2; i++ {
		api.request("POST", batchActionPath, "deleter", purge, 200, `"id":"1","message":""`)
	}
	api.request("POST", importPath, "creator", creation, 200, "该草稿已被彻底删除", `"id":"2","message":""`)
	api.request("POST", batchActionPath, "deleter", remove, 200, "文章或版本不存在")
	for _, table := range []string{"project_chapters", "guest_messages", "article_likes", "article_favorites",
		"article_view", "article_tag", "article_publication_tags", "article_publications", "article_asset_references", "article_revisions"} {
		for id, want := range map[int]int64{1: 0, 2: 1} {
			var count int64
			if err := api.db.Table(table).Where("article_id = ?", id).Count(&count).Error; err != nil || count != want {
				t.Fatalf("%s article %d count=%d want=%d err=%v", table, id, count, want, err)
			}
		}
	}
	for _, query := range []string{"articles WHERE id = 2", "article_assets", "tag", "favorite_folders",
		"project_stages", "project_columns WHERE version = 2", "guest_messages WHERE article_id = 0",
		"article_operations WHERE result LIKE '%keep-text%'"} {
		var n int
		if err := api.db.Raw(fmt.Sprintf("SELECT COUNT(*) FROM %s", query)).Scan(&n).Error; err != nil || n != 1 {
			t.Fatalf("unexpected changes to %s: count=%d err=%v", query, n, err)
		}
	}
	for _, query := range []string{"articles WHERE id = 1", "article_operations WHERE result LIKE '%hidden-text%'"} {
		var n int
		if err := api.db.Raw(fmt.Sprintf("SELECT COUNT(*) FROM %s", query)).Scan(&n).Error; err != nil || n != 0 {
			t.Fatalf("leftover data in %s: count=%d err=%v", query, n, err)
		}
	}
}
