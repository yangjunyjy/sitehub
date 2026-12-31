// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package editor

import (
	"encoding/json"
	"io"
	"net/http"

	"sitehub/service/blog/api/internal/logic/editor"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func BatchArticleActionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.BatchArticleActionRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil || decoder.Decode(new(any)) != io.EOF {
			httpx.ErrorCtx(r.Context(), w, status.Error(codes.InvalidArgument, "文章批量操作请求格式无效"))
			return
		}

		l := editor.NewBatchArticleActionLogic(r.Context(), svcCtx)
		resp, err := l.BatchArticleAction(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
