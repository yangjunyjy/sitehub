package projects

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	logicshared "sitehub/service/blog/api/internal/logic"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
)

type DeleteProjectLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteProjectLogic(ctx context.Context, s *svc.ServiceContext) *DeleteProjectLogic {
	return &DeleteProjectLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

func (l *DeleteProjectLogic) DeleteProject(req *types.DeleteProjectRequest) (*types.Response, error) {
	if _, err := l.svcCtx.Require(l.ctx, "blog:project:delete", "admin", true); err != nil {
		return nil, err
	}
	return logicshared.Done(l.svcCtx.Core.Projects.Delete(req.ID))
}
