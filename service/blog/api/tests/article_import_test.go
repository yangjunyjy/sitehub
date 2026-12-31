package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"sitehub/service/blog/model/entity"
	pb "sitehub/service/rbac/rpc/pb/rbac"
)

type articleAuth struct{ pb.RbacClient }

func (articleAuth) Authorize(_ context.Context, req *pb.AuthorizeRequest, _ ...grpc.CallOption) (*pb.Principal, error) {
	if req.Token == "" {
		return nil, status.Error(codes.Unauthenticated, "请登录")
	}
	if req.Audience == "admin" && req.Secure {
		if req.Token == "creator" && req.Permission == "blog:article:create" {
			return &pb.Principal{Id: 7, Name: "编辑", Permissions: []string{"blog:article:create"}}, nil
		}
		if req.Token == "deleter" && req.Permission == "blog:article:delete" {
			return &pb.Principal{Id: 8, Permissions: []string{"blog:article:delete"}}, nil
		}
	}
	return nil, status.Error(codes.PermissionDenied, "permission denied")
}

const importPath = "admin/articles/import"
const importOne = `{"requestID":"import-001","input":{"title":"第一篇","content":"# 标题\n正文"}}`

func TestImportArticlesKeepsSuccessfulDraftsOnErrorsAndRetry(t *testing.T) {
	api := newBlogAPI(t, articleAuth{})
	if err := api.db.Exec(`CREATE TRIGGER reject_revision BEFORE INSERT ON article_revisions
		WHEN NEW.payload LIKE '%failed-body%' BEGIN SELECT RAISE(ABORT, 'private database message'); END`).Error; err != nil {
		t.Fatal(err)
	}
	body := `{"items":[` + importOne + `,
		{"requestID":"import-002","input":{"title":"测试回滚","content":"failed-body"}},
		{"requestID":"import-003","input":{"content":"   "}},
		{"requestID":"import-004","input":{"content":"无效分类","category_id":12345}},
		{"requestID":"import-005","input":{"title":"第五篇","content":"末篇"}}]}`
	first := api.request("POST", importPath, "creator", body, 200,
		`"requestID":"import-001","id":"1","message":""`,
		`"requestID":"import-002","id":"0","message":"保存草稿失败`,
		`"requestID":"import-003","id":"0","message":"文章正文不能为空"`,
		`"requestID":"import-004","id":"0","message":"分类、标签或资源不存在或不可用"`,
		`"requestID":"import-005","id":"2","message":""`)
	if strings.Contains(first, "private database message") || strings.Contains(first, "failed-body") {
		t.Fatalf("leaked internal error or body: %s", first)
	}
	if retry := api.request("POST", importPath, "creator", body, 200); retry != first {
		t.Fatalf("retry response changed: %s", retry)
	}
	api.request("POST", importPath, "creator", `{"items":[`+strings.Replace(importOne, "第一篇", "替换", 1)+`]}`, 200, "请求编号已用于其他内容")
	if err := api.db.Exec("DROP TRIGGER reject_revision").Error; err != nil {
		t.Fatal(err)
	}
	api.request("POST", importPath, "creator", body, 200, `"requestID":"import-002","id":"3","message":""`)

	for table, want := range map[string]int64{"articles": 3, "article_revisions": 3, "article_operations": 3, "article_publications": 0} {
		var count int64
		if err := api.db.Table(table).Count(&count).Error; err != nil || count != want {
			t.Fatalf("%s count=%d want=%d err=%v", table, count, want, err)
		}
	}
	var saved entity.Article
	if err := api.db.First(&saved, 1).Error; err != nil || saved.Title != "第一篇" || saved.Content != "# 标题\n正文" || saved.Status != 0 || saved.Version != 1 || saved.CreatedBy != 7 {
		t.Fatalf("invalid saved draft: %+v %v", saved, err)
	}
}

func TestImportArticlesRejectsUnauthorizedOrInvalidBatchesBeforeWriting(t *testing.T) {
	api := newBlogAPI(t, articleAuth{})
	body := `{"items":[` + importOne + `]}`
	api.request("POST", importPath, "", body, 401)
	api.request("POST", importPath, "viewer", body, 403)
	many := make([]string, 101)
	for i := range many {
		many[i] = strings.Replace(importOne, "import-001", fmt.Sprintf("import-%03d", i), 1)
	}
	for _, invalid := range []string{
		`{"items":[]}`,
		`{"items":[` + importOne + `,` + importOne + `]}`,
		`{"items":[` + importOne + `,{"requestID":"x","input":{"content":"test"}}]}`,
		`{"items":[` + strings.Join(many, ",") + `]}`,
		strings.Replace(body, `"requestID"`, `"id":1,"requestID"`, 1),
		strings.Replace(body, `"title"`, `"status":1,"title"`, 1),
		body + body,
		body + strings.Repeat(" ", 8<<20),
	} {
		api.request("POST", importPath, "creator", invalid, 400)
	}
	var count int64
	if err := api.db.Table("articles").Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("unexpected article writes: count=%d err=%v", count, err)
	}
}
