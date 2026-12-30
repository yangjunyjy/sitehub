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

type PublicProjectsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublicProjectsLogic(ctx context.Context, s *svc.ServiceContext) *PublicProjectsLogic {
	return &PublicProjectsLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

func (l *PublicProjectsLogic) PublicProjects(req *types.PublicProjectsRequest) (*types.Response, error) {
	value, err := l.svcCtx.Core.Projects.BrowsePublic(l.ctx, domain.ProjectListQuery{
		Tag:      req.Tag,
		Page:     int(req.Page),
		PageSize: int(req.PageSize),
		Keyword:  req.Keyword,
		Category: req.Category,
		Status:   req.Status,
		Sort:     req.Sort,
	})
	return logicshared.ReplyAs[payload.ProjectPage](value, err)
}
