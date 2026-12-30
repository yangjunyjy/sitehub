package projects

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	logicshared "sitehub/service/blog/api/internal/logic"
	"sitehub/service/blog/api/internal/payload"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
)

type AdminProjectLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAdminProjectLogic(ctx context.Context, s *svc.ServiceContext) *AdminProjectLogic {
	return &AdminProjectLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

func (l *AdminProjectLogic) AdminProject(req *types.AdminProjectRequest) (*types.Response, error) {
	actor, err := l.svcCtx.Require(l.ctx, "blog:project:list", "admin", false)
	if err != nil {
		return nil, err
	}
	value, err := l.svcCtx.Core.Projects.AdminDetail(l.ctx, logicshared.ProjectActor(actor), req.ID)
	return logicshared.ReplyAs[payload.ProjectView](value, err)
}
