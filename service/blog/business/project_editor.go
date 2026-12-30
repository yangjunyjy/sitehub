package business

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"sitehub/common/errorx"
	"sitehub/service/blog/domain"
	repository "sitehub/service/blog/model"
	"sitehub/service/blog/model/entity"
)

var projectSlug = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._~-]{0,199}$`)

func validProjectSlug(slug string) bool { return projectSlug.MatchString(slug) }

func validProjectStatus(value string) bool {
	return value == "规划中" || value == "进行中" || value == "已完成" || value == "维护中"
}

func validPublication(value string) bool {
	return value == "draft" || value == "published" || value == "archived"
}

func projectLink(value string, local bool) bool {
	if value == "" {
		return true
	}
	if utf8.RuneCountInString(value) > 2048 || strings.Contains(value, "\\") || strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || u.User != nil {
		return false
	}
	if local && strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
		return true
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

func projectTags(tags []string) (string, error) {
	clean := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" || slices.Contains(clean, tag) {
			continue
		}
		if utf8.RuneCountInString(tag) > 50 || len(clean) >= 32 {
			return "", errorx.Invalid("最多设置 32 个技术标签，每个标签不超过 50 字")
		}
		clean = append(clean, tag)
	}
	data, err := json.Marshal(clean)
	return string(data), err
}

func projectColumn(input domain.SaveProjectCommand, actor domain.ProjectActor) (*entity.ProjectColumn, error) {
	row := &entity.ProjectColumn{
		ID: input.ID, Title: strings.TrimSpace(input.Title), Slug: strings.TrimSpace(input.Slug),
		Summary: strings.TrimSpace(input.Summary), Description: strings.TrimSpace(input.Description),
		Cover: strings.TrimSpace(input.Cover), DemoURL: strings.TrimSpace(input.DemoURL), RepoURL: strings.TrimSpace(input.RepoURL),
		Category: strings.TrimSpace(input.Category), Status: strings.TrimSpace(input.Status), Progress: input.Progress,
		Featured: input.Featured, SortOrder: input.SortOrder, PublicationStatus: strings.TrimSpace(input.PublicationStatus),
		AuthorID: actor.ID, AuthorName: strings.TrimSpace(input.AuthorName), CreatedBy: actor.ID, UpdatedBy: actor.ID, Version: 1,
	}
	if row.Category == "" {
		row.Category = "技术专题"
	}
	if row.Status == "" {
		row.Status = "规划中"
	}
	if row.PublicationStatus == "" {
		row.PublicationStatus = "draft"
	}
	switch {
	case row.Title == "" || utf8.RuneCountInString(row.Title) > 200:
		return nil, errorx.Invalid("请输入 1 至 200 字的专栏标题")
	case !validProjectSlug(row.Slug):
		return nil, errorx.Invalid("专栏 URL 标识格式无效")
	case !validProjectStatus(row.Status) || !validPublication(row.PublicationStatus):
		return nil, errorx.Invalid("项目状态或发布状态无效")
	case row.Progress > 100 || row.SortOrder < 0 || row.SortOrder > math.MaxInt32:
		return nil, errorx.Invalid("项目进度应为 0 至 100，排序应为非负整数")
	case utf8.RuneCountInString(row.Category) > 50 || utf8.RuneCountInString(row.AuthorName) > 100:
		return nil, errorx.Invalid("专栏分类最多 50 字，作者名最多 100 字")
	case len(row.Summary) > math.MaxUint16 || len(row.Description) > math.MaxUint16:
		return nil, errorx.Invalid("专栏简介或说明过长")
	case !projectLink(row.Cover, true):
		return nil, errorx.Invalid("封面需要使用站内路径或 HTTP(S) 地址")
	case !projectLink(row.DemoURL, false) || !projectLink(row.RepoURL, false):
		return nil, errorx.Invalid("演示和仓库链接需要使用有效的 HTTP(S) 地址")
	}
	tags, err := projectTags(input.Tags)
	row.Tags = tags
	return row, err
}

func validateDirectory(stages []domain.ProjectStageInput) ([]uint64, error) {
	stageIDs := make(map[uint64]bool)
	articles := make(map[uint64]bool)
	var ids []uint64
	for i, stage := range stages {
		if stage.ID != 0 && stageIDs[stage.ID] {
			return nil, errorx.Invalid("请勿重复提交同一阶段")
		}
		stageIDs[stage.ID] = true
		title := strings.TrimSpace(stage.Title)
		if title == "" || utf8.RuneCountInString(title) > 200 || len(stage.Description) > math.MaxUint16 || stage.SortOrder < 0 {
			return nil, errorx.Invalid(fmt.Sprintf("请检查第 %d 阶段的标题、说明和排序", i+1))
		}
		for _, chapter := range stage.Articles {
			if chapter.ArticleID == 0 || chapter.SortOrder < 0 {
				return nil, errorx.Invalid(fmt.Sprintf("第 %d 阶段的文章或顺序无效", i+1))
			}
			if articles[chapter.ArticleID] {
				return nil, errorx.Invalid("同一篇文章不能在专栏中重复出现")
			}
			articles[chapter.ArticleID] = true
			ids = append(ids, chapter.ArticleID)
		}
	}
	slices.Sort(ids)
	return ids, nil
}

func (s *projectService) Save(ctx context.Context, actor domain.ProjectActor, input domain.SaveProjectCommand) (domain.ProjectView, error) {
	if actor.ID == 0 || (input.ID == 0 && !actor.CanCreate) || (input.ID != 0 && !actor.CanUpdate) {
		return domain.ProjectView{}, domain.ErrProjectForbidden
	}
	if input.ID != 0 && (input.Version == nil || *input.Version == 0) {
		return domain.ProjectView{}, errorx.Invalid("修改专栏需要有效版本号，请刷新后重试")
	}
	row, err := projectColumn(input, actor)
	if err != nil {
		return domain.ProjectView{}, err
	}
	ids, err := validateDirectory(input.Stages)
	if err != nil {
		return domain.ProjectView{}, err
	}
	var result domain.ProjectView
	err = s.repo.WithContext(ctx).WithTransaction(func(repo repository.ProjectRepository) error {
		// All directory changes and deletion serialize on the project row.
		if err := checkProjectReferences(repo, row, actor, input, ids); err != nil {
			return err
		}
		if err := repo.SaveColumn(row); err != nil {
			return err
		}
		if err := replaceDirectory(repo, row.ID, input.Stages); err != nil {
			return err
		}
		updated, err := repo.GetByID(row.ID)
		if err != nil {
			return err
		}
		result, err = projectDetail(repo, updated, false, actor.CanReadArticles)
		return err
	})
	if err != nil {
		return domain.ProjectView{}, err
	}
	return result, nil
}

func checkProjectReferences(repo repository.ProjectRepository, row *entity.ProjectColumn, actor domain.ProjectActor, input domain.SaveProjectCommand, ids []uint64) error {
	owned := make(map[uint64]bool)
	if row.ID == 0 {
		if input.Version != nil {
			return errorx.Invalid("新建专栏不能指定版本号")
		}
	} else {
		existing, err := repo.LockColumn(row.ID)
		if err != nil {
			return err
		}
		if existing.Version != *input.Version {
			return errorx.Conflicting("专栏已被其他人修改，请重新加载后再保存")
		}
		row.CreatedAt, row.CreatedBy, row.AuthorID = existing.CreatedAt, existing.CreatedBy, existing.AuthorID
		row.Version = existing.Version + 1
		for _, stage := range existing.Stages {
			owned[stage.ID] = true
		}
	}
	for _, stage := range input.Stages {
		if stage.ID != 0 && !owned[stage.ID] {
			return errorx.Conflicting("目录已变更或阶段不属于当前专栏，请重新加载")
		}
	}
	// A project editor without library access may reorder or remove existing links only.
	if len(ids) > 0 && !actor.CanReadArticles {
		if row.ID == 0 {
			return domain.ErrProjectForbidden
		}
		linked, err := repo.LinkedArticles(row.ID)
		if err != nil {
			return err
		}
		slices.Sort(linked)
		for _, id := range ids {
			if _, ok := slices.BinarySearch(linked, id); !ok {
				return domain.ErrProjectForbidden
			}
		}
	}
	found, err := repo.LockArticles(ids)
	if err != nil {
		return err
	}
	if !slices.Equal(ids, found) {
		return errorx.Conflicting("目录中有已删除或不存在的文章，请解除关联后再保存")
	}
	return nil
}

func replaceDirectory(repo repository.ProjectRepository, id uint64, stages []domain.ProjectStageInput) error {
	if err := repo.DeleteChapters(id); err != nil {
		return err
	}
	var keep []uint64
	var chapters []entity.ProjectChapter
	for _, stage := range stages {
		row := entity.ProjectStage{
			ID: stage.ID, ProjectID: id, Title: strings.TrimSpace(stage.Title),
			Description: strings.TrimSpace(stage.Description), SortOrder: stage.SortOrder,
		}
		if err := repo.SaveStage(&row); err != nil {
			return err
		}
		keep = append(keep, row.ID)
		for _, item := range stage.Articles {
			chapters = append(chapters, entity.ProjectChapter{
				ProjectID: id, StageID: row.ID, ArticleID: item.ArticleID,
				SortOrder: item.SortOrder, Required: item.Required,
			})
		}
	}
	if err := repo.DeleteStagesExcept(id, keep); err != nil {
		return err
	}
	return repo.InsertChapters(chapters)
}

func (s *projectService) Delete(ctx context.Context, actor domain.ProjectActor, id, version uint64) error {
	if actor.ID == 0 || !actor.CanDelete {
		return domain.ErrProjectForbidden
	}
	if id == 0 || version == 0 {
		return errorx.Invalid("删除专栏需要有效的 ID 和版本号，请刷新后重试")
	}
	return s.repo.WithContext(ctx).WithTransaction(func(repo repository.ProjectRepository) error {
		row, err := repo.LockColumn(id)
		if err != nil {
			return err
		}
		if version != row.Version {
			return errorx.Conflicting("专栏已变更，请刷新后再确认删除")
		}
		// Stages and links are owned by the project. Source articles remain independent.
		if err := repo.DeleteChapters(id); err != nil {
			return err
		}
		if err := repo.DeleteStagesExcept(id, nil); err != nil {
			return err
		}
		return repo.DeleteColumn(id)
	})
}
