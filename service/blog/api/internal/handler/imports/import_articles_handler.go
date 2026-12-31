// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package imports

import (
	"encoding/json"
	"io"
	"net/http"

	"sitehub/service/blog/api/internal/logic/imports"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
	"sitehub/service/blog/domain"

	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ImportArticlesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ImportArticlesRequest
		if err := parseImportRequest(http.MaxBytesReader(w, r.Body, 8<<20), &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := imports.NewImportArticlesLogic(r.Context(), svcCtx)
		resp, err := l.ImportArticles(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

// Stop at the item limit even if a small JSON document contains millions of
// empty objects. No writes are made until the whole envelope has been checked.
func parseImportRequest(body io.Reader, req *types.ImportArticlesRequest) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	consume := func(want any) bool {
		token, err := decoder.Token()
		return err == nil && token == want
	}
	invalid := status.Error(codes.InvalidArgument, "导入请求格式无效，请检查字段和文件大小")
	if !consume(json.Delim('{')) || !consume("items") || !consume(json.Delim('[')) {
		return invalid
	}
	for decoder.More() {
		if len(req.Items) >= domain.MaxArticleImports {
			return status.Error(codes.InvalidArgument, "每次最多导入 100 篇文章")
		}
		var item types.ImportArticleItem
		if err := decoder.Decode(&item); err != nil {
			return invalid
		}
		req.Items = append(req.Items, item)
	}
	if !consume(json.Delim(']')) || !consume(json.Delim('}')) {
		return invalid
	}
	if _, err := decoder.Token(); err != io.EOF {
		return invalid
	}
	return nil
}
