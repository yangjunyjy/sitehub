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

type AdminProjectsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAdminProjectsLogic(ctx context.Context, s *svc.ServiceContext) *AdminProjectsLogic {
	return &AdminProjectsLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

func (l *AdminProjectsLogic) AdminProjects(req *types.AdminProjectsRequest) (*types.Response, error) {
	actor, err := l.svcCtx.Require(l.ctx, "blog:project:list", "admin", false)
	if err != nil {
		return nil, err
	}
	value, err := l.svcCtx.Core.Projects.BrowseAdmin(l.ctx, logicshared.ProjectActor(actor), domain.ProjectListQuery{
		Category: req.Category, Tag: req.Tag, PublicationStatus: req.PublicationStatus,
		Page: int(req.Page), PageSize: int(req.PageSize), Keyword: req.Keyword, Status: req.Status, Sort: req.Sort,
	})
	return logicshared.ReplyAs[payload.ProjectPage](value, err)
}
