package reader

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"sitehub/service/blog/api/internal/logic"
	"sitehub/service/blog/api/internal/svc"
	"sitehub/service/blog/api/internal/types"
)

type DeleteFavoriteFolderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteFavoriteFolderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteFavoriteFolderLogic {
	return &DeleteFavoriteFolderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteFavoriteFolderLogic) DeleteFavoriteFolder(req *types.DeleteFavoriteFolderRequest) (*types.Response, error) {
	member, err := l.svcCtx.Member(l.ctx)
	if err != nil {
		return nil, err
	}
	return logic.Done(l.svcCtx.Core.Reader.DeleteFolder(l.ctx, member.Id, req.FolderID))
}
