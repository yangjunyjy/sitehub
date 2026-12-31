// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package imports

import (
	"context"

	logicshared "sitehub/service/blog/api/internal/logic"
	"sitehub/service/blog/api/internal/payload"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
	"sitehub/service/blog/domain"

	"github.com/zeromicro/go-zero/core/logx"
)

type ImportArticlesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewImportArticlesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ImportArticlesLogic {
	return &ImportArticlesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ImportArticlesLogic) ImportArticles(req *types.ImportArticlesRequest) (*types.Response, error) {
	principal, err := l.svcCtx.Require(l.ctx, "blog:article:create", "admin", true)
	if err != nil {
		return nil, err
	}
	var items []domain.ImportArticleItem
	if err := logicshared.DecodeRequest(req.Items, &items); err != nil {
		return nil, logicshared.Classify(domain.ErrInvalidArticle)
	}
	result, err := l.svcCtx.Core.Articles.ImportArticles(l.ctx, logicshared.ArticleActor(principal), items)
	return logicshared.ReplyAs[payload.ImportArticlesResult](result, err)
}
