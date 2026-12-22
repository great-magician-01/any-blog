// Package posts 实现文章、分类、标签、搜索与预览等用例。
package posts

import (
	"context"
	"errors"
	"strings"

	"github.com/great-magician-01/any-blog/internal/content"
	"github.com/great-magician-01/any-blog/internal/entity"
)

const (
	defaultLimit = 6
	maxLimit     = 50
)

// Service 负责文章的业务规则：输入规范化、派生字段、slug 生成与渲染。
type Service struct {
	store PostStore
}

func New(store PostStore) *Service {
	return &Service{store: store}
}

// List 返回游标分页的文章列表；草稿按更新时间排序，已发布文章按发布时间倒序。
func (s *Service) List(ctx context.Context, params entity.ListParams) (*entity.ListResult, error) {
	if params.Status != entity.StatusDraft {
		params.Status = entity.StatusPublished
	}
	if params.Limit <= 0 {
		params.Limit = defaultLimit
	}
	if params.Limit > maxLimit {
		params.Limit = maxLimit
	}
	if params.Cursor != "" {
		ts, id, err := decodeCursor(params.Cursor)
		if err != nil {
			return nil, entity.BadRequest("invalid_cursor", "无效的分页游标")
		}
		params.Before = &entity.PostCursor{Time: ts, ID: id}
	}

	items, total, err := s.store.List(ctx, params)
	if err != nil {
		return nil, err
	}
	next := ""
	if len(items) > params.Limit {
		items = items[:params.Limit]
		last := items[len(items)-1]
		if params.Status == entity.StatusDraft {
			next = encodeCursor(last.UpdatedAt, last.ID)
		} else if last.PublishedAt != nil {
			next = encodeCursor(*last.PublishedAt, last.ID)
		}
	}
	if items == nil {
		items = []entity.PostSummary{}
	}
	return &entity.ListResult{Items: items, NextCursor: next, Total: total}, nil
}

// GetBySlug 读取文章详情，并按展示格式生成清洗后的渲染结果。
func (s *Service) GetBySlug(ctx context.Context, slug string) (*entity.Post, error) {
	post, err := s.store.GetBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return nil, entity.NotFound("文章不存在")
		}
		return nil, err
	}
	render(post)
	return post, nil
}

// Create 校验并规范化输入后新建文章。
func (s *Service) Create(ctx context.Context, in entity.PostInput) (*entity.Post, error) {
	if err := normalize(&in); err != nil {
		return nil, err
	}
	slug := content.NewPostSlug(in.Title)
	id, err := s.store.Create(ctx, slug, in)
	if err != nil {
		return nil, err
	}
	return s.postByID(ctx, id)
}

// Update 校验并规范化输入后更新文章。
func (s *Service) Update(ctx context.Context, id int64, in entity.PostInput) (*entity.Post, error) {
	if err := normalize(&in); err != nil {
		return nil, err
	}
	if err := s.store.Update(ctx, id, in); err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return nil, entity.NotFound("文章不存在")
		}
		return nil, err
	}
	return s.postByID(ctx, id)
}

// Delete 删除文章，不存在时返回 404 对应的业务错误。
func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.store.Delete(ctx, id); err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return entity.NotFound("文章不存在")
		}
		return err
	}
	return nil
}

func (s *Service) Categories(ctx context.Context) ([]entity.Category, error) {
	return s.store.Categories(ctx)
}

func (s *Service) Tags(ctx context.Context) ([]entity.Tag, error) {
	return s.store.Tags(ctx)
}

// Preview 使用与保存文章相同的渲染与清洗逻辑，给编辑器提供预览 HTML。
func (s *Service) Preview(format, source string) string {
	if format == entity.FormatMD {
		return content.RenderMarkdown(source)
	}
	return content.SanitizeHTML(source)
}

func (s *Service) postByID(ctx context.Context, id int64) (*entity.Post, error) {
	post, err := s.store.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return nil, entity.NotFound("文章不存在")
		}
		return nil, err
	}
	render(post)
	return post, nil
}

func render(post *entity.Post) {
	if post.DisplayFormat == entity.FormatMD {
		post.RenderedHTML = content.RenderMarkdown(post.ContentMD)
	} else {
		post.RenderedHTML = content.SanitizeHTML(post.ContentHTML)
	}
}

// normalize 校验并规范化文章输入：标题、状态、展示格式、正文清洗与派生摘要/封面/阅读时长。
func normalize(in *entity.PostInput) error {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return entity.BadRequest("invalid_request", "标题不能为空")
	}
	if len([]rune(in.Title)) > 120 {
		return entity.BadRequest("invalid_request", "标题最多 120 个字")
	}
	if in.Status != entity.StatusPublished {
		in.Status = entity.StatusDraft
	}
	if in.DisplayFormat != entity.FormatMD {
		in.DisplayFormat = entity.FormatHTML
	}

	in.ContentHTML = content.SanitizeHTML(in.ContentHTML)

	// 摘要、封面、阅读时长都跟随“展示格式”取对应的那份内容。
	mdSource, htmlSource := in.ContentMD, in.ContentHTML
	if in.DisplayFormat == entity.FormatMD {
		htmlSource = ""
	} else {
		mdSource = ""
	}

	if in.Status == entity.StatusPublished {
		if strings.TrimSpace(mdSource) == "" && strings.TrimSpace(htmlSource) == "" {
			return entity.BadRequest("invalid_request", "发布前需要填写正文，且与展示格式一致")
		}
	}

	in.ReadingMinutes = content.ReadingMinutes(mdSource, htmlSource)
	in.CoverURL = content.FirstImage(mdSource, htmlSource)

	in.Summary = strings.TrimSpace(in.Summary)
	if in.Summary == "" {
		in.Summary = content.Excerpt(mdSource, htmlSource, 120)
	} else if len([]rune(in.Summary)) > 200 {
		in.Summary = string([]rune(in.Summary)[:200])
	}
	return nil
}
