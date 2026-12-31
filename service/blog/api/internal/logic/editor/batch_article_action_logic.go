// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package editor

import (
	"context"

	logicshared "sitehub/service/blog/api/internal/logic"
	"sitehub/service/blog/api/internal/payload"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
	"sitehub/service/blog/domain"

	"github.com/zeromicro/go-zero/core/logx"
)

type BatchArticleActionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBatchArticleActionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BatchArticleActionLogic {
	return &BatchArticleActionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BatchArticleActionLogic) BatchArticleAction(req *types.BatchArticleActionRequest) (*types.Response, error) {
	principal, err := l.svcCtx.Require(l.ctx, "blog:article:delete", "admin", true)
	if err != nil {
		return nil, err
	}
	var actions []domain.ArticleAction
	if err := logicshared.DecodeRequest(req.Items, &actions); err != nil {
		return nil, logicshared.Classify(domain.ErrInvalidArticle)
	}
	result, err := l.svcCtx.Core.Articles.BatchArticleAction(l.ctx, logicshared.ArticleActor(principal), req.Action, actions)
	return logicshared.ReplyAs[payload.BatchArticleResult](result, err)
}
