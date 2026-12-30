package business

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"sitehub/common/errorx"
	"sitehub/service/blog/domain"
	repository "sitehub/service/blog/model"
	"sitehub/service/blog/model/entity"
)

type ProjectService interface {
	BrowsePublic(context.Context, domain.ProjectListQuery) (domain.ProjectPage, error)
	PublicDetail(context.Context, string) (domain.ProjectView, error)
	BrowseAdmin(context.Context, domain.ProjectActor, domain.ProjectListQuery) (domain.ProjectPage, error)
	AdminDetail(context.Context, domain.ProjectActor, uint64) (domain.ProjectView, error)
	Save(context.Context, domain.ProjectActor, domain.SaveProjectCommand) (domain.ProjectView, error)
	Delete(context.Context, domain.ProjectActor, uint64, uint64) error
}

type projectService struct {
	repo repository.ProjectRepository
}

func NewProjectService(repo repository.ProjectRepository) ProjectService {
	return &projectService{repo: repo}
}

func (s *projectService) BrowsePublic(ctx context.Context, input domain.ProjectListQuery) (domain.ProjectPage, error) {
	input.PublicationStatus = "published"
	return s.browse(ctx, input, true)
}

func (s *projectService) BrowseAdmin(ctx context.Context, actor domain.ProjectActor, input domain.ProjectListQuery) (domain.ProjectPage, error) {
	if actor.ID == 0 || !actor.CanRead {
		return domain.ProjectPage{}, domain.ErrProjectForbidden
	}
	// Older consoles sent the publication filter in status.
	if input.PublicationStatus == "" && validPublication(input.Status) {
		input.PublicationStatus, input.Status = input.Status, ""
	}
	return s.browse(ctx, input, false)
}

func (s *projectService) browse(ctx context.Context, q domain.ProjectListQuery, public bool) (domain.ProjectPage, error) {
	q.Keyword = strings.TrimSpace(q.Keyword)
	q.Category = strings.TrimSpace(q.Category)
	q.Tag = strings.TrimSpace(q.Tag)
	q.Status = strings.TrimSpace(q.Status)
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 20
	}
	if q.Page < 1 || q.Page > 1_000_000 || q.PageSize < 1 || q.PageSize > 100 {
		return domain.ProjectPage{}, errorx.Invalid("专栏分页参数无效，每页最多 100 条")
	}
	if (q.Status != "" && !validProjectStatus(q.Status)) || (q.PublicationStatus != "" && !validPublication(q.PublicationStatus)) {
		return domain.ProjectPage{}, errorx.Invalid("专栏筛选状态无效")
	}
	if q.Sort != "" && q.Sort != "featured" && q.Sort != "latest" && q.Sort != "oldest" {
		return domain.ProjectPage{}, errorx.Invalid("专栏排序方式无效")
	}
	page := domain.ProjectPage{Page: q.Page, PageSize: q.PageSize}
	err := s.repo.WithContext(ctx).WithTransaction(func(repo repository.ProjectRepository) error {
		rows, total, err := repo.List(q, public)
		if err != nil {
			return err
		}
		page.Total = total
		for _, row := range rows {
			view := projectView(&row.ProjectColumn, public)
			view.ArticleCount, view.StageCount = row.ArticleCount, row.StageCount
			page.Items = append(page.Items, view)
		}
		if public {
			// Options cover every published project, independent of the current page or filters.
			facets, err := repo.PublicFacets()
			if err != nil {
				return err
			}
			page.Categories, page.Tags = projectOptions(facets)
		}
		return nil
	})
	if err != nil {
		return domain.ProjectPage{}, err
	}
	return page, nil
}

func projectOptions(facets []repository.ProjectFacet) ([]domain.ProjectCategory, []string) {
	counts := make(map[string]int)
	tags := make(map[string]bool)
	for _, item := range facets {
		if item.Category != "" {
			counts[item.Category]++
		}
		for _, tag := range decodeTags(item.Tags) {
			tags[tag] = true
		}
	}
	var categories []domain.ProjectCategory
	for _, name := range slices.Sorted(maps.Keys(counts)) {
		categories = append(categories, domain.ProjectCategory{Name: name, Count: counts[name]})
	}
	slices.SortStableFunc(categories, func(a, b domain.ProjectCategory) int { return b.Count - a.Count })
	return categories, slices.Sorted(maps.Keys(tags))
}

func (s *projectService) PublicDetail(ctx context.Context, slug string) (domain.ProjectView, error) {
	slug = strings.TrimSpace(slug)
	if !validProjectSlug(slug) {
		return domain.ProjectView{}, errorx.Invalid("专栏 URL 标识无效")
	}
	return s.detail(ctx, 0, slug, false)
}

func (s *projectService) AdminDetail(ctx context.Context, actor domain.ProjectActor, id uint64) (domain.ProjectView, error) {
	if actor.ID == 0 || !actor.CanRead {
		return domain.ProjectView{}, domain.ErrProjectForbidden
	}
	if id == 0 {
		return domain.ProjectView{}, errorx.Invalid("专栏 ID 必须大于 0")
	}
	return s.detail(ctx, id, "", actor.CanReadArticles)
}

func (s *projectService) detail(ctx context.Context, id uint64, slug string, canReadDrafts bool) (domain.ProjectView, error) {
	var result domain.ProjectView
	err := s.repo.WithContext(ctx).WithTransaction(func(repo repository.ProjectRepository) error {
		var item *entity.ProjectColumn
		var err error
		if slug != "" {
			item, err = repo.GetPublicBySlug(slug)
		} else {
			item, err = repo.GetByID(id)
		}
		if err != nil {
			return err
		}
		result, err = projectDetail(repo, item, slug != "", canReadDrafts)
		return err
	})
	if err != nil {
		return domain.ProjectView{}, err
	}
	return result, nil
}

func projectView(item *entity.ProjectColumn, public bool) domain.ProjectView {
	view := domain.ProjectView{
		ID: item.ID, Slug: item.Slug, Title: item.Title, Summary: item.Summary, Description: item.Description,
		Cover: item.Cover, DemoURL: item.DemoURL, RepoURL: item.RepoURL, SortOrder: item.SortOrder,
		Category: item.Category, Status: item.Status, Progress: item.Progress, Tags: decodeTags(item.Tags),
		Featured: item.Featured, PublicationStatus: item.PublicationStatus, UpdatedAt: item.UpdatedAt,
		StageCount: len(item.Stages),
	}
	if item.AuthorID != 0 || item.AuthorName != "" {
		view.Author = &domain.ProjectAuthor{Name: item.AuthorName}
		if !public {
			view.Author.ID = item.AuthorID
		}
	}
	if !public {
		view.Version = item.Version
	}
	return view
}

func projectDetail(repo repository.ProjectRepository, item *entity.ProjectColumn, public, canReadDrafts bool) (domain.ProjectView, error) {
	rows, err := repo.Chapters(item.ID, public, canReadDrafts)
	if err != nil {
		return domain.ProjectView{}, err
	}
	byStage := make(map[uint64][]domain.ProjectArticleView, len(item.Stages))
	for _, row := range rows {
		article := domain.ProjectArticleView{
			ID: row.ArticleID, Title: row.Title, Summary: row.Summary, Required: row.Required,
			Published: row.Published, PublishedAt: row.PublishedAt, Unavailable: row.Unavailable,
		}
		switch {
		case row.Unavailable:
			article.Title = "文章已删除或不存在"
		case row.Published:
			article.ReadingTime = max(1, (row.Characters+449)/450)
		case !canReadDrafts:
			article.Title = "未公开文章"
		}
		byStage[row.StageID] = append(byStage[row.StageID], article)
	}
	view := projectView(item, public)
	for _, stage := range item.Stages {
		articles := byStage[stage.ID]
		view.Stages = append(view.Stages, domain.ProjectStageView{
			ID: stage.ID, Title: stage.Title, Description: stage.Description, Articles: articles,
		})
		view.ArticleCount += len(articles)
	}
	return view, nil
}

func decodeTags(value string) []string {
	var tags []string
	if err := json.Unmarshal([]byte(value), &tags); err != nil {
		return nil
	}
	return tags
}
