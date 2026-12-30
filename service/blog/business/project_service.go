package business

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"sitehub/service/blog/domain"
	blogrepository "sitehub/service/blog/model"
	blogentity "sitehub/service/blog/model/entity"
)

type ProjectService interface {
	BrowsePublic(domain.ProjectListQuery) (domain.ProjectPage, error)
	PublicDetail(string) (domain.ProjectView, error)
	BrowseAdmin(domain.ProjectListQuery) (domain.ProjectPage, error)
	AdminDetail(uint64) (domain.ProjectView, error)
	Save(uint64, domain.SaveProjectCommand) (domain.ProjectView, error)
	Delete(uint64) error
}

type projectService struct {
	repo blogrepository.ProjectRepository
}

func NewProjectService(repo blogrepository.ProjectRepository) ProjectService {
	return &projectService{repo: repo}
}

func (s *projectService) BrowsePublic(input domain.ProjectListQuery) (domain.ProjectPage, error) {
	items, total, err := s.repo.ListPublic(blogrepository.ProjectListQuery{
		Keyword:  input.Keyword,
		Category: input.Category,
		Status:   input.Status,
		Sort:     input.Sort,
		Page:     input.Page,
		PageSize: input.PageSize,
	})
	if err != nil {
		return domain.ProjectPage{}, err
	}
	page := input.Page
	if page < 1 {
		page = 1
	}
	pageSize := input.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	result := domain.ProjectPage{Total: total, Page: page, PageSize: pageSize, Items: make([]domain.ProjectView, 0, len(items))}
	for _, item := range items {
		result.Items = append(result.Items, projectView(item))
	}
	return result, nil
}

func (s *projectService) PublicDetail(slug string) (domain.ProjectView, error) {
	item, err := s.repo.GetPublicBySlug(slug)
	if err != nil {
		return domain.ProjectView{}, err
	}
	return projectView(item), nil
}

func (s *projectService) BrowseAdmin(input domain.ProjectListQuery) (domain.ProjectPage, error) {
	items, total, err := s.repo.ListAdmin(blogrepository.ProjectListQuery{
		Keyword:  input.Keyword,
		Status:   input.Status,
		Sort:     input.Sort,
		Page:     input.Page,
		PageSize: input.PageSize,
	})
	if err != nil {
		return domain.ProjectPage{}, err
	}
	page, pageSize := input.Page, input.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	result := domain.ProjectPage{Total: total, Page: page, PageSize: pageSize, Items: make([]domain.ProjectView, 0, len(items))}
	for _, item := range items {
		result.Items = append(result.Items, projectView(item))
	}
	return result, nil
}

func (s *projectService) AdminDetail(id uint64) (domain.ProjectView, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return domain.ProjectView{}, err
	}
	return projectView(item), nil
}

func (s *projectService) Save(actorID uint64, input domain.SaveProjectCommand) (domain.ProjectView, error) {
	if strings.TrimSpace(input.Title) == "" || !regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._~-]*$`).MatchString(input.Slug) {
		return domain.ProjectView{}, fmt.Errorf("项目标题和 slug 格式无效")
	}
	if input.Progress > 100 {
		input.Progress = 100
	}
	if input.PublicationStatus == "" {
		input.PublicationStatus = "draft"
	}
	if input.PublicationStatus != "draft" && input.PublicationStatus != "published" && input.PublicationStatus != "archived" {
		return domain.ProjectView{}, fmt.Errorf("项目发布状态无效")
	}
	if input.Category == "" {
		input.Category = "技术专题"
	}
	if input.Status == "" {
		input.Status = "规划中"
	}
	var result domain.ProjectView
	err := s.repo.WithTransaction(func(repo blogrepository.ProjectRepository) error {
		project := &blogentity.ProjectColumn{
			ID:                input.ID,
			Title:             strings.TrimSpace(input.Title),
			Slug:              strings.TrimSpace(input.Slug),
			Cover:             strings.TrimSpace(input.Cover),
			Summary:           strings.TrimSpace(input.Summary),
			Description:       strings.TrimSpace(input.Description),
			Category:          strings.TrimSpace(input.Category),
			Status:            strings.TrimSpace(input.Status),
			Progress:          input.Progress,
			Tags:              encodeTags(input.Tags),
			Featured:          input.Featured,
			PublicationStatus: input.PublicationStatus,
			AuthorID:          actorID,
			AuthorName:        strings.TrimSpace(input.AuthorName),
			UpdatedBy:         actorID,
		}
		if input.ID != 0 {
			existing, err := repo.GetByID(input.ID)
			if err != nil {
				return err
			}
			project.CreatedAt = existing.CreatedAt
			project.CreatedBy = existing.CreatedBy
			project.AuthorID = existing.AuthorID
			if project.AuthorName == "" {
				project.AuthorName = existing.AuthorName
			}
		}
		if project.CreatedBy == 0 {
			project.CreatedBy = actorID
		}
		if err := repo.SaveColumn(project); err != nil {
			return err
		}
		if err := repo.DeleteStages(project.ID); err != nil {
			return err
		}
		for stageIndex, inputStage := range input.Stages {
			stage := &blogentity.ProjectStage{ProjectID: project.ID, Title: strings.TrimSpace(inputStage.Title), Description: strings.TrimSpace(inputStage.Description), SortOrder: inputStage.SortOrder}
			if stage.Title == "" {
				stage.Title = fmt.Sprintf("阶段 %d", stageIndex+1)
			}
			if stage.SortOrder == 0 {
				stage.SortOrder = stageIndex
			}
			if err := repo.SaveStage(stage); err != nil {
				return err
			}
			for articleIndex, inputArticle := range inputStage.Articles {
				if inputArticle.ArticleID == 0 {
					return fmt.Errorf("阶段 %d 存在无效文章", stageIndex+1)
				}
				exists, err := repo.ArticleExists(inputArticle.ArticleID)
				if err != nil {
					return err
				}
				if !exists {
					return fmt.Errorf("文章 %d 不存在", inputArticle.ArticleID)
				}
				order := inputArticle.SortOrder
				if order == 0 {
					order = articleIndex
				}
				if err := repo.SaveChapter(&blogentity.ProjectChapter{ProjectID: project.ID, StageID: stage.ID, ArticleID: inputArticle.ArticleID, SortOrder: order, Required: inputArticle.Required}); err != nil {
					return err
				}
			}
		}
		updated, err := repo.GetByID(project.ID)
		if err != nil {
			return err
		}
		result = projectView(updated)
		return nil
	})
	return result, err
}

func (s *projectService) Delete(id uint64) error {
	if id == 0 {
		return fmt.Errorf("项目 ID 必须大于 0")
	}
	return s.repo.Delete(id)
}

func projectView(item *blogentity.ProjectColumn) domain.ProjectView {
	view := domain.ProjectView{
		ID:                item.ID,
		Slug:              item.Slug,
		Title:             item.Title,
		Cover:             item.Cover,
		Summary:           item.Summary,
		Description:       item.Description,
		Category:          item.Category,
		Status:            item.Status,
		Progress:          item.Progress,
		Tags:              decodeTags(item.Tags),
		Featured:          item.Featured,
		PublicationStatus: item.PublicationStatus,
		UpdatedAt:         item.UpdatedAt,
		ArticleCount:      0,
		StageCount:        len(item.Stages),
		Stages:            make([]domain.ProjectStageView, 0, len(item.Stages)),
	}
	if item.AuthorID != 0 || item.AuthorName != "" {
		view.Author = &domain.ProjectAuthor{ID: item.AuthorID, Name: item.AuthorName}
	}
	for _, stage := range item.Stages {
		stageView := domain.ProjectStageView{
			ID:          stage.ID,
			Title:       stage.Title,
			Description: stage.Description,
			Articles:    make([]domain.ProjectArticleView, 0, len(stage.Chapters)),
		}
		for _, chapter := range stage.Chapters {
			if chapter.Article == nil {
				continue
			}
			stageView.Articles = append(stageView.Articles, domain.ProjectArticleView{
				ID:          chapter.Article.ID,
				Title:       chapter.Article.Title,
				Summary:     chapter.Article.Summary,
				ReadingTime: readingTime(chapter.Article.Content),
				PublishedAt: chapter.Article.PublishedAt,
			})
			view.ArticleCount++
		}
		view.Stages = append(view.Stages, stageView)
	}
	return view
}

func decodeTags(value string) []string {
	var tags []string
	if json.Unmarshal([]byte(value), &tags) == nil {
		return tags
	}
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if tag := strings.TrimSpace(part); tag != "" {
			result = append(result, tag)
		}
	}
	return result
}

func encodeTags(tags []string) string {
	clean := make([]string, 0, len(tags))
	for _, tag := range tags {
		if value := strings.TrimSpace(tag); value != "" {
			clean = append(clean, value)
		}
	}
	data, _ := json.Marshal(clean)
	return string(data)
}

func readingTime(content string) int {
	minutes := utf8.RuneCountInString(content) / 450
	if minutes < 1 {
		return 1
	}
	return minutes
}
