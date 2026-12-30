package projects

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	logicprojects "sitehub/service/blog/api/internal/logic/projects"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
)

func AdminProjectsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdminProjectsRequest
		if err := parseProjectQuery(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		logic := logicprojects.NewAdminProjectsLogic(r.Context(), svcCtx)
		resp, err := logic.AdminProjects(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
