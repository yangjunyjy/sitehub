package business

import (
	"context"
	"errors"
	"strings"

	"sitehub/common/errorx"
	"sitehub/service/blog/domain"
)

func (s *articleService) ImportArticles(ctx context.Context, actor domain.ArticleActor, items []domain.ImportArticleItem) (domain.ImportArticlesResult, error) {
	var result domain.ImportArticlesResult
	if actor.ID == 0 || !actor.CanCreate {
		return result, domain.ErrArticleForbidden
	}
	if len(items) == 0 || len(items) > domain.MaxArticleImports {
		return result, errorx.Invalid("每次可导入 1 至 100 篇文章")
	}
	// Validate operation keys before any write so each response identifies one input.
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		key := item.RequestID
		if !validOperationID(key) {
			return result, errorx.Invalid("导入请求编号无效")
		}
		if seen[key] {
			return result, errorx.Invalid("导入请求编号重复")
		}
		seen[key] = true
	}

	result.Items = make([]domain.ImportArticleResult, len(items))
	for i, item := range items {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		row := &result.Items[i]
		row.RequestID = item.RequestID
		if strings.TrimSpace(item.Input.Content) == "" {
			row.Message = "文章正文不能为空"
			continue
		}
		// Each call owns its transaction, audit trail and idempotency record.
		draft, err := s.SaveDraft(actor, domain.SaveArticle{RequestID: item.RequestID, Input: item.Input})
		if err != nil {
			row.Message = importArticleError(err)
			continue
		}
		row.ID = draft.ID
	}
	return result, nil
}

func importArticleError(err error) string {
	switch {
	case errors.Is(err, domain.ErrArticleConflict):
		return "当前请求编号已用于其他内容，请重新导入"
	case errors.Is(err, domain.ErrArticleNotFound):
		return "该草稿已被彻底删除，请重新导入"
	case errors.Is(err, domain.ErrArticleReference):
		return domain.ErrArticleReference.Error()
	case errors.Is(err, domain.ErrArticleSlug):
		return domain.ErrArticleSlug.Error()
	case errors.Is(err, domain.ErrInvalidArticle):
		return domain.ErrInvalidArticle.Error()
	default:
		return "保存草稿失败，请稍后重试"
	}
}
