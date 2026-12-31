package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/router"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"

	"sitehub/common/apiresponse"
	"sitehub/common/rpcx"
	"sitehub/common/runtimeconf"
	"sitehub/service/blog"
	"sitehub/service/blog/api/internal/handler"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/business"
	"sitehub/service/blog/model/entity"
	"sitehub/service/blog/model/mysql"
	"sitehub/service/blog/model/schema"
	pb "sitehub/service/rbac/rpc/pb/rbac"
)

type projectAuth struct{ pb.RbacClient }

func (projectAuth) Authorize(_ context.Context, req *pb.AuthorizeRequest, _ ...grpc.CallOption) (*pb.Principal, error) {
	if req.Token == "" || req.Audience != "admin" {
		return nil, status.Error(codes.Unauthenticated, "请登录")
	}
	if !strings.HasPrefix(req.Permission, "blog:project:") || req.Secure != (req.Permission != "blog:project:list") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}
	if req.Token == "editor" {
		return &pb.Principal{Id: 8, Name: "编排员", Permissions: []string{"blog:project:list", "blog:project:update"}}, nil
	}
	return &pb.Principal{Id: 7, Name: "private-login", SuperAdmin: true}, nil
}

type blogAPI struct {
	t   *testing.T
	db  *gorm.DB
	mux http.Handler
}

func newProjectAPI(t *testing.T) blogAPI {
	t.Helper()
	return newBlogAPI(t, projectAuth{})
}

func newBlogAPI(t *testing.T, auth pb.RbacClient) blogAPI {
	t.Helper()
	apiresponse.Install()
	db, err := (runtimeconf.Database{Driver: "sqlite", DSN: ":memory:", MaxOpen: 1, MaxIdle: 1}).Open()
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	t.Cleanup(func() { pool.Close() })
	if err := schema.Apply(db); err != nil {
		t.Fatal(err)
	}
	core := &blog.Module{
		Projects: business.NewProjectService(mysql.NewProjectRepository(db)),
		Articles: business.NewArticleService(mysql.NewArticleRepositoryImpl(db)),
	}
	server, err := rest.NewServer(rest.RestConf{})
	if err != nil {
		t.Fatal(err)
	}
	handler.RegisterHandlers(server, &svc.ServiceContext{Core: core, Rbac: auth})
	mux := router.NewRouter()
	for _, route := range server.Routes() {
		if err := mux.Handle(route.Method, route.Path, rpcx.HTTPContext(route.Handler)); err != nil {
			t.Fatal(err)
		}
	}
	return blogAPI{t, db, mux}
}

func (api blogAPI) request(method, path, token, body string, want int, fields ...string) string {
	api.t.Helper()
	req := httptest.NewRequest(method, "/v1/blog/"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	api.mux.ServeHTTP(w, req)
	got := w.Body.String()
	if w.Code != want {
		api.t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, got)
	}
	for _, field := range fields {
		if !strings.Contains(got, field) {
			api.t.Fatalf("%s: missing %q in %s", path, field, got)
		}
	}
	return got
}

func (api blogAPI) articles() {
	api.t.Helper()
	for _, record := range []any{
		&entity.Article{ID: 1, Title: "草稿标题", Summary: "草稿简介", Status: 1, Slug: "one"},
		&entity.Article{ID: 2, Title: "未发布新文", Slug: "two"},
		&entity.Article{ID: 3, Title: "草稿三", Slug: "three", Status: 1},
		&entity.ArticlePublication{ArticleID: 1, Title: "线上标题", Content: strings.Repeat("文", 451), Payload: `{"summary":"线上简介"}`, PublishedAt: time.Now()},
		&entity.ArticlePublication{ArticleID: 3, Title: "另一篇", Content: "正文", Payload: `{}`, PublishedAt: time.Now()},
	} {
		if err := api.db.Create(record).Error; err != nil {
			api.t.Fatal(err)
		}
	}
}

const projectSavePath = "admin/projects/save"
const projectBody = `{"title":"搜索工具","slug":"search","authorName":"测试作者","publicationStatus":"published","category":"开发工具","status":"维护中",
"tags":[" Go ","Go","SQLite"],"progress":60,"featured":true,"sortOrder":7,"repoUrl":"https://example.org/code","demoUrl":"https://example.org/demo",
"stages":[{"title":"实现","sortOrder":1,"articles":[{"articleId":1,"required":true,"sortOrder":1},{"articleId":3,"sortOrder":0}]},{"title":"设计","articles":[{"articleId":2}]}]}`

func TestProjectDirectoryUsesOnlyVisibleSnapshots(t *testing.T) {
	api := newProjectAPI(t)
	api.articles()
	api.request("POST", projectSavePath, "admin", projectBody, 200, `"version":"1"`, `"articleCount":"3"`, `"name":"测试作者"`, `"published":false`, "未发布新文", `"required":true`)
	api.request("POST", projectSavePath, "admin", `{"title":"保密","slug":"secret","tags":["私密"],"category":"内部"}`, 200)
	api.request("POST", projectSavePath, "admin", `{"title":"另一个","slug":"another","tags":["GoLand"],"publicationStatus":"published"}`, 200)
	api.request("GET", "projects/detail?slug=secret", "", "", 404)
	api.request("GET", "admin/projects?publicationStatus=draft", "admin", "", 200, `"total":"1"`, "保密")
	api.request("GET", "admin/projects?status=published", "admin", "", 200, `"total":"2"`)
	api.request("GET", "admin/projects?status=维护中&publicationStatus=published", "admin", "", 200, `"total":"1"`, `"articleCount":"3"`)
	api.request("GET", "projects?pageSize=1", "", "", 200, `"total":"2"`, "搜索工具", `"stageCount":"2"`, `"stages":[]`, `"articleCount":"2"`)
	list := api.request("GET", "projects?tag=Go&keyword=测试作者&status=维护中&category=开发工具", "", "", 200, `"total":"1"`, `"tags":["Go","SQLite"]`, `"name":"开发工具","count":"1"`, "GoLand")
	api.request("GET", "projects?tag=Go", "", "", 200, `"total":"1"`)
	detail := api.request("GET", "projects/detail?slug=search", "", "", 200, "线上标题", "线上简介", `"readingTime":"2"`, `"required":true`, `"articleCount":"2"`, `"demoUrl":"https://example.org/demo"`)
	if strings.Index(detail, "设计") > strings.Index(detail, "实现") || strings.Index(detail, "另一篇") > strings.Index(detail, "线上标题") {
		t.Fatal(detail)
	}
	for _, field := range []string{"草稿", "private-login", "保密", "未发布新文", "私密", "内部", "version", "createdBy", "updatedBy"} {
		if strings.Contains(detail+list, field) {
			t.Fatalf("public response contains %q: %s %s", field, detail, list)
		}
	}
	if err := api.db.Model(&entity.Article{}).Where("id = 1").Update("status", 0).Error; err != nil {
		t.Fatal(err)
	}
	if err := api.db.Model(&entity.Article{}).Where("id = 3").Update("deleted_at", time.Now()).Error; err != nil {
		t.Fatal(err)
	}
	api.request("GET", "projects/detail?slug=search", "", "", 200, `"articleCount":"0"`)
	api.request("GET", "projects?tag=Go", "", "", 200, `"articleCount":"0"`)
	admin := api.request("GET", "admin/projects/detail?id=1", "editor", "", 200, `"unavailable":true`, "未公开文章")
	if strings.Contains(admin, "草稿") || strings.Contains(admin, "未发布新文") {
		t.Fatal(admin)
	}
}

func TestProjectEditRollbackPermissionsAndDeletion(t *testing.T) {
	api := newProjectAPI(t)
	api.articles()
	api.request("POST", projectSavePath, "admin", projectBody, 200)
	api.request("POST", projectSavePath, "admin", projectBody, 409, "URL")
	api.request("POST", projectSavePath, "admin", `{"title":"其他","slug":"other","stages":[{"title":"其他阶段"}]}`, 200)
	api.request("POST", projectSavePath, "editor", `{"title":"新建","slug":"new"}`, 403)
	api.request("POST", projectSavePath, "editor", `{"id":2,"version":1,"title":"其他","slug":"other","stages":[{"title":"新阶段","articles":[{"articleId":1}]}]}`, 403)
	api.request("POST", projectSavePath, "admin", `{"id":1,"version":1,"title":"错误","slug":"wrong","stages":[{"id":3,"title":"其他阶段"}]}`, 409)
	api.request("POST", projectSavePath, "admin", `{"id":1,"version":1,"title":"错误","slug":"wrong","stages":[{"title":"无效","articles":[{"articleId":999}]}]}`, 409)
	update := `{"id":1,"version":1,"title":"已撤回","authorName":"测试作者","slug":"search","stages":[{"id":2,"title":"合并","articles":[{"articleId":1,"required":true}]}]}`
	// Force failure after the column and stage writes, before the new link is saved.
	if err := api.db.Exec(`CREATE TRIGGER stop_link BEFORE INSERT ON project_chapters BEGIN SELECT RAISE(ABORT, 'private database message'); END`).Error; err != nil {
		t.Fatal(err)
	}
	if body := api.request("POST", projectSavePath, "admin", update, 500); strings.Contains(body, "private") {
		t.Fatal(body)
	}
	api.request("GET", "projects/detail?slug=search", "", "", 200, "搜索工具", "设计", "实现", `"articleCount":"2"`)
	if err := api.db.Exec("DROP TRIGGER stop_link").Error; err != nil {
		t.Fatal(err)
	}
	api.request("POST", projectSavePath, "editor", update, 200, `"version":"2"`, `"id":"2","title":"合并"`, `"articleCount":"1"`, `"featured":false`, `"progress":"0"`, "测试作者")
	api.request("POST", projectSavePath, "editor", update, 409)
	api.request("GET", "projects/detail?slug=search", "", "", 404)
	api.request("POST", "admin/projects/delete", "editor", `{"id":1,"version":2}`, 403)
	api.request("POST", "admin/projects/delete", "admin", `{"id":1,"version":1}`, 409)
	api.request("POST", "admin/projects/delete?id=2", "admin", `{"id":1,"version":2}`, 200)
	api.request("POST", "admin/projects/delete", "admin", `{"id":1,"version":2}`, 404)
	api.request("GET", "admin/projects/detail?id=2", "admin", "", 200, "其他阶段")
	for table, want := range map[string]int64{"project_chapters": 0, "project_stages": 1, "project_columns": 1, "articles": 3, "article_publications": 2} {
		var n int64
		if err := api.db.Table(table).Count(&n).Error; err != nil || n != want {
			t.Errorf("%s: got %d, want %d: %v", table, n, want, err)
		}
	}
}

func TestProjectRequestValidation(t *testing.T) {
	api := newProjectAPI(t)
	api.request("GET", "admin/projects", "", "", 401)
	api.request("GET", "admin/projects/detail", "admin", `{"id":1}`, 400)
	api.request("GET", "admin/projects/detail?id=x", "admin", "", 400)
	api.request("GET", "projects?page=-1", "", "", 400)
	api.request("GET", "projects/detail?slug=bad%20slug", "", "", 400)
	api.request("POST", projectSavePath, "admin", `{"id":1,"title":"无版本修改","slug":"missing-version"}`, 400)
	for _, body := range []string{`{}`, `{"id":1}`, `{"id":1,"version":0}`, `{"id":0}`, `{"id":-1}`, `{"id":"NaN"}`, `{"id":1,"version":1,"unknown":2}`, `{"id":1,"version":1}{}`} {
		api.request("POST", "admin/projects/delete?id=1", "admin", body, 400)
	}
	for _, field := range []string{
		`"repoUrl":"javascript:bad"`, `"demoUrl":"//example.org"`, `"cover":"/\\example.org"`,
		`"cover":"https://u:p@example.org"`, `"status":"无效"`, `"publicationStatus":"public"`, `"progress":101`,
		`"stages":[{"title":" "}]`, `"stages":[{"title":"A","articles":[{"articleId":1}]},{"title":"B","articles":[{"articleId":1}]}]`,
	} {
		api.request("POST", projectSavePath, "admin", `{"title":"测试","slug":"test",`+field+`}`, 400)
	}
}
