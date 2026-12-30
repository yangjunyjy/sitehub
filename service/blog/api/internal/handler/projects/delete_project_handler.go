package projects

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	logicprojects "sitehub/service/blog/api/internal/logic/projects"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
)

func DeleteProjectHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DeleteProjectRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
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
