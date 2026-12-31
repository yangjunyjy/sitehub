package business

import (
	"context"
	"errors"

	"sitehub/common/errorx"
	"sitehub/service/blog/domain"
	repository "sitehub/service/blog/model"
)

func (s *articleService) BatchArticleAction(ctx context.Context, actor domain.ArticleActor, action string, items []domain.ArticleAction) (domain.BatchArticleResult, error) {
	var result domain.BatchArticleResult
	if actor.ID == 0 || !actor.CanDelete {
		return result, domain.ErrArticleForbidden
	}
	if action != "delete" && action != "restore" && action != "purge" {
		return result, errorx.Invalid("不支持的文章批量操作")
	}
	if len(items) < 1 || len(items) > 50 {
		return result, errorx.Invalid("每次可操作 1 至 50 篇文章")
	}
	ids := make([]uint64, 0, len(items))
	seen := make(map[uint64]bool)
	keys := make(map[string]bool)
	for _, item := range items {
		if item.ID == 0 || item.Version == 0 || !validOperationID(item.RequestID) {
			return result, errorx.Invalid("请检查文章 ID、版本和请求编号")
		}
		if seen[item.ID] || keys[item.RequestID] {
			return result, errorx.Invalid("同批文章 ID 和请求编号不能重复")
		}
		seen[item.ID], keys[item.RequestID] = true, true
		ids = append(ids, item.ID)
	}

	var snapshots map[uint64]*repository.ArticlePurgeSnapshot
	if action == "purge" {
		var err error
		snapshots, err = s.articleRepo.WithContext(ctx).PreparePurge(ids)
		if err != nil {
			return result, err
		}
	}
	result.Items = make([]domain.BatchArticleResultItem, len(items))
	for i, item := range items {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		item.Action = action
		var err error
		if action == "purge" {
			err = s.purgeArticle(actor, item, snapshots[item.ID])
		} else {
			_, err = s.ActOnArticle(actor, item)
		}
		result.Items[i] = domain.BatchArticleResultItem{ID: item.ID, Message: batchActionError(err)}
	}
	return result, nil
}

func (s *articleService) purgeArticle(actor domain.ArticleActor, cmd domain.ArticleAction, snapshot *repository.ArticlePurgeSnapshot) error {
	_, err := s.editorMutation(actor, cmd.RequestID, cmd, func(repo repository.ArticleRepository) (domain.ArticleView, error) {
		var receipt domain.ArticleView
		row, err := repo.WorkflowGet(cmd.ID, true)
		if err != nil {
			return receipt, err
		}
		if row.DeletedAt == nil || row.Status != 0 {
			return receipt, domain.ErrArticleState
		}
		if row.Version != cmd.Version || snapshot == nil || snapshot.Version != cmd.Version {
			return receipt, domain.ErrArticleConflict
		}
		if err := repo.PurgeTrashedArticle(row.ID, actor.ID, *snapshot); err != nil {
			return receipt, err
		}
		receipt.ID, receipt.Version = row.ID, row.Version
		return receipt, nil
	})
	return err
}

func batchActionError(err error) string {
	if err == nil {
		return ""
	}
	for _, public := range []error{domain.ErrArticleNotFound, domain.ErrArticleConflict, domain.ErrArticleState, domain.ErrArticleForbidden} {
		if errors.Is(err, public) {
			return public.Error()
		}
	}
	return "操作失败，请刷新后重试"
}
