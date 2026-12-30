package projects

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	logicprojects "sitehub/service/blog/api/internal/logic/projects"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
)

func DeleteProjectHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DeleteProjectRequest
		if err := parseProjectBody(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if req.ID == 0 || req.Version == 0 {
			httpx.ErrorCtx(r.Context(), w, status.Error(codes.InvalidArgument, "删除专栏需要有效的 ID 和版本号，请刷新后重试"))
			return
		}
		logic := logicprojects.NewDeleteProjectLogic(r.Context(), svcCtx)
		resp, err := logic.DeleteProject(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
