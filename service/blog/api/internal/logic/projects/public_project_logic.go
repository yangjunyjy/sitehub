package projects

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	logicshared "sitehub/service/blog/api/internal/logic"
	"sitehub/service/blog/api/internal/payload"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
)

type PublicProjectLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublicProjectLogic(ctx context.Context, s *svc.ServiceContext) *PublicProjectLogic {
	return &PublicProjectLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

func (l *PublicProjectLogic) PublicProject(req *types.PublicProjectRequest) (*types.Response, error) {
	value, err := l.svcCtx.Core.Projects.PublicDetail(l.ctx, req.Slug)
	return logicshared.ReplyAs[payload.ProjectView](value, err)
}
