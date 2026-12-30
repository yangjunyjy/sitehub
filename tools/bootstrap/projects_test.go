package main

import (
	"context"
	"path/filepath"
	"testing"

	"sitehub/common/runtimeconf"
	"sitehub/service/blog/model/entity"
	rbac "sitehub/service/rbac/model/entity"
)

func TestBlogUpgradePreservesProjectDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "blog.db")
	t.Setenv("BLOG_DB_DSN", path)
	if err := run("blog", "sqlite", false); err != nil {
		t.Fatal(err)
	}
	db, err := (runtimeconf.Database{Driver: "sqlite", DSN: path, MaxOpen: 1}).Open()
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	defer pool.Close()

	// Recreate the v8 column layout with a published project and an existing link.
	for _, sql := range []string{
		"UPDATE microservice_schema SET version = 8 WHERE id = 1",
		"ALTER TABLE project_columns DROP COLUMN version",
		"ALTER TABLE project_columns DROP COLUMN sort_order",
		"ALTER TABLE project_columns DROP COLUMN demo_url",
		"ALTER TABLE project_columns DROP COLUMN repo_url",
		"INSERT INTO project_columns (id,title,slug,publication_status,tags) VALUES (11,'原有专栏','legacy','published','Go, Vue')",
		"INSERT INTO project_stages (id,project_id,title) VALUES (21,11,'搭建环境')",
		"INSERT INTO project_chapters (project_id,stage_id,article_id,required) VALUES (11,21,31,1)",
	} {
		if err := db.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := run("blog", "sqlite", false); err != nil {
			t.Fatal(err)
		}
	}
	if err := runtimeconf.RequireOwner(context.Background(), db, "blog"); err != nil {
		t.Fatal(err)
	}
	var row entity.ProjectColumn
	if err := db.Preload("Stages.Chapters").First(&row, 11).Error; err != nil {
		t.Fatal(err)
	}
	if row.Version != 1 || row.SortOrder != 0 || row.Slug != "legacy" || row.PublicationStatus != "published" || row.Tags != `["Go","Vue"]` ||
		len(row.Stages) != 1 || row.Stages[0].ID != 21 || len(row.Stages[0].Chapters) != 1 ||
		row.Stages[0].Chapters[0].ArticleID != 31 || !row.Stages[0].Chapters[0].Required {
		t.Fatalf("lost project during upgrade: %+v", row)
	}
}

func TestProjectEditorUpgradePreservesRoleScope(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rbac.db")
	t.Setenv("RBAC_DB_DSN", path)
	if err := run("rbac", "sqlite", false); err != nil {
		t.Fatal(err)
	}
	db, err := (runtimeconf.Database{Driver: "sqlite", DSN: path, MaxOpen: 1}).Open()
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	defer pool.Close()
	// Existing readers only had the list page. Authors had an additional create grant.
	if err := db.Where("component IN ?", []string{"blog/projects/editor/index", "blog/projects/create/index"}).Delete(&rbac.SysMenu{}).Error; err != nil {
		t.Fatal(err)
	}
	for _, role := range []int{10, 11} {
		if err := db.Exec(`INSERT INTO sys_role_menu (role_id, menu_id, created_at)
			SELECT ?, id, CURRENT_TIMESTAMP FROM sys_menu WHERE component = 'blog/projects/index'`, role).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Exec(`INSERT INTO sys_role_menu (role_id, menu_id, created_at)
		SELECT 11, id, CURRENT_TIMESTAMP FROM sys_menu WHERE menu_type = 3 AND perms = 'blog:project:create'`).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := run("rbac", "sqlite", false); err != nil {
			t.Fatal(err)
		}
	}
	for _, sample := range []struct {
		role int
		page string
		want int64
	}{{10, "editor", 1}, {10, "create", 0}, {11, "editor", 1}, {11, "create", 1}} {
		var count int64
		err := db.Table("sys_role_menu rm").Joins("JOIN sys_menu m ON m.id = rm.menu_id").
			Where("rm.role_id = ? AND m.component = ? AND m.is_visible = 0", sample.role, "blog/projects/"+sample.page+"/index").Count(&count).Error
		if err != nil || count != sample.want {
			t.Errorf("%+v: got %d, err %v", sample, count, err)
		}
	}
}
