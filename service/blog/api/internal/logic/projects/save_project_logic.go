package projects

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	logicshared "sitehub/service/blog/api/internal/logic"
	"sitehub/service/blog/api/internal/payload"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
	"sitehub/service/blog/domain"
)

type SaveProjectLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSaveProjectLogic(ctx context.Context, s *svc.ServiceContext) *SaveProjectLogic {
	return &SaveProjectLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

func (l *SaveProjectLogic) SaveProject(req *types.SaveProjectRequest) (*types.Response, error) {
	permission := "blog:project:create"
	if req.ID != 0 {
		permission = "blog:project:update"
	}
	actor, err := l.svcCtx.Require(l.ctx, permission, "admin", true)
	if err != nil {
		return nil, err
	}
	var input domain.SaveProjectCommand
	if err := logicshared.DecodeRequest(req, &input); err != nil {
		return nil, err
	}
	value, err := l.svcCtx.Core.Projects.Save(l.ctx, logicshared.ProjectActor(actor), input)
	return logicshared.ReplyAs[payload.ProjectView](value, err)
}
