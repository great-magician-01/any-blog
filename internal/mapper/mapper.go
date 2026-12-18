// Package mapper 把领域模型转换为接口的 JSON 契约，避免把展示细节带进 handler 与 entity。
package mapper

import (
	"time"

	"github.com/great-magician-01/any-blog/internal/entity"
)

// UserJSON 是账号接口的公开表示（不包含密码哈希）。
type UserJSON struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

func User(u *entity.User) UserJSON {
	return UserJSON{ID: u.ID, Username: u.Username, DisplayName: u.DisplayName}
}

// CategoryJSON 是带已发布文章数的分类。
type CategoryJSON struct {
	ID    int64  `json:"id"`
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Count int    `json:"count"`
}

func category(c *entity.Category) *CategoryJSON {
	if c == nil {
		return nil
	}
	return &CategoryJSON{ID: c.ID, Slug: c.Slug, Name: c.Name, Color: c.Color, Count: c.Count}
}

func Categories(items []entity.Category) []CategoryJSON {
	out := make([]CategoryJSON, 0, len(items))
	for _, c := range items {
		out = append(out, CategoryJSON{ID: c.ID, Slug: c.Slug, Name: c.Name, Color: c.Color, Count: c.Count})
	}
	return out
}

// TagJSON 是带已发布文章数的标签。
type TagJSON struct {
	ID    int64  `json:"id"`
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func Tags(items []entity.Tag) []TagJSON {
	out := make([]TagJSON, 0, len(items))
	for _, t := range items {
		out = append(out, TagJSON{ID: t.ID, Slug: t.Slug, Name: t.Name, Count: t.Count})
	}
	return out
}

// PostSummaryJSON 是卡片流字段。
type PostSummaryJSON struct {
	ID             int64         `json:"id"`
	Slug           string        `json:"slug"`
	Title          string        `json:"title"`
	Summary        string        `json:"summary"`
	CoverURL       string        `json:"cover_url"`
	Status         string        `json:"status"`
	ReadingMinutes int           `json:"reading_minutes"`
	PublishedAt    *time.Time    `json:"published_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
	Category       *CategoryJSON `json:"category,omitempty"`
}

func summary(s entity.PostSummary) PostSummaryJSON {
	return PostSummaryJSON{
		ID:             s.ID,
		Slug:           s.Slug,
		Title:          s.Title,
		Summary:        s.Summary,
		CoverURL:       s.CoverURL,
		Status:         s.Status,
		ReadingMinutes: s.ReadingMinutes,
		PublishedAt:    s.PublishedAt,
		UpdatedAt:      s.UpdatedAt,
		Category:       category(s.Category),
	}
}

func PostSummaries(items []entity.PostSummary) []PostSummaryJSON {
	out := make([]PostSummaryJSON, 0, len(items))
	for _, s := range items {
		out = append(out, summary(s))
	}
	return out
}

// PostJSON 是详情与编辑页使用的完整文章。
type PostJSON struct {
	PostSummaryJSON
	ContentMD     string    `json:"content_md"`
	ContentHTML   string    `json:"content_html"`
	DisplayFormat string    `json:"display_format"`
	RenderedHTML  string    `json:"rendered_html"`
	Tags          []TagJSON `json:"tags"`
}

func Post(p *entity.Post) PostJSON {
	return PostJSON{
		PostSummaryJSON: summary(p.PostSummary),
		ContentMD:       p.ContentMD,
		ContentHTML:     p.ContentHTML,
		DisplayFormat:   p.DisplayFormat,
		RenderedHTML:    p.RenderedHTML,
		Tags:            Tags(p.Tags),
	}
}

// PostListJSON 是游标分页结果。
type PostListJSON struct {
	Items      []PostSummaryJSON `json:"items"`
	NextCursor string            `json:"next_cursor"`
	Total      int               `json:"total"`
}

func PostList(r *entity.ListResult) PostListJSON {
	return PostListJSON{
		Items:      PostSummaries(r.Items),
		NextCursor: r.NextCursor,
		Total:      r.Total,
	}
}

// UploadJSON 是上传成功后的返回体。
type UploadJSON struct {
	URL  string `json:"url"`
	Mime string `json:"mime"`
	Kind string `json:"kind"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

func Upload(u *entity.Upload) UploadJSON {
	return UploadJSON{URL: u.URL, Mime: u.Mime, Kind: string(u.Kind), Name: u.Name, Size: u.Size}
}
