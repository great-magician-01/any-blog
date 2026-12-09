package posts

import "time"

// Category 带已发布文章数，供左栏与导航使用。
type Category struct {
	ID    int64  `json:"id"`
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Count int    `json:"count"`
}

// Tag 带已发布文章数。
type Tag struct {
	ID    int64  `json:"id"`
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// PostSummary 是卡片流需要的字段。
type PostSummary struct {
	ID             int64      `json:"id"`
	Slug           string     `json:"slug"`
	Title          string     `json:"title"`
	Summary        string     `json:"summary"`
	CoverURL       string     `json:"cover_url"`
	Status         string     `json:"status"`
	ReadingMinutes int        `json:"reading_minutes"`
	PublishedAt    *time.Time `json:"published_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	Category       *Category  `json:"category,omitempty"`
}

// Post 是详情与编辑页使用的完整数据。Markdown 与 HTML 两份内容独立存储。
type Post struct {
	PostSummary
	ContentMD     string `json:"content_md"`
	ContentHTML   string `json:"content_html"`
	DisplayFormat string `json:"display_format"`
	RenderedHTML  string `json:"rendered_html"`
	Tags          []Tag  `json:"tags"`
}

// PostInput 是新建/更新文章的请求体。
type PostInput struct {
	Title         string   `json:"title"`
	ContentMD     string   `json:"content_md"`
	ContentHTML   string   `json:"content_html"`
	DisplayFormat string   `json:"display_format"`
	CategoryID    *int64   `json:"category_id"`
	Summary       string   `json:"summary"`
	CoverURL      string   `json:"cover_url"`
	Tags          []string `json:"tags"`
	Status        string   `json:"status"`

	// 服务端派生字段，忽略客户端传值。
	ReadingMinutes int    `json:"-"`
	DerivedCover   string `json:"-"`
}

// ListParams 对应列表查询。
type ListParams struct {
	Status   string
	Category string
	Tag      string
	Query    string
	Cursor   string
	Limit    int
}

// ListResult 是游标分页结果。
type ListResult struct {
	Items      []PostSummary `json:"items"`
	NextCursor string        `json:"next_cursor"`
	Total      int           `json:"total"`
}
