package entity

import "time"

const (
	StatusDraft     = "draft"
	StatusPublished = "published"

	FormatHTML = "html"
	FormatMD   = "md"
)

// Category 带已发布文章数，供左栏与导航使用。
type Category struct {
	ID    int64
	Slug  string
	Name  string
	Color string
	Count int
}

// Tag 带已发布文章数。
type Tag struct {
	ID    int64
	Slug  string
	Name  string
	Count int
}

// PostSummary 是卡片流需要的字段。
type PostSummary struct {
	ID             int64
	Slug           string
	Title          string
	Summary        string
	CoverURL       string
	Status         string
	ReadingMinutes int
	PublishedAt    *time.Time
	UpdatedAt      time.Time
	Category       *Category
}

// Post 是详情与编辑页使用的完整数据。Markdown 与 HTML 两份内容独立存储，
// RenderedHTML 由 service 按展示格式渲染得出。
type Post struct {
	PostSummary
	ContentMD     string
	ContentHTML   string
	DisplayFormat string
	RenderedHTML  string
	Tags          []Tag
}

// PostInput 是新建/更新文章的输入；ReadingMinutes 为服务端派生字段。
type PostInput struct {
	Title          string
	ContentMD      string
	ContentHTML    string
	DisplayFormat  string
	CategoryID     *int64
	Summary        string
	CoverURL       string
	Tags           []string
	Status         string
	ReadingMinutes int
}

// PostCursor 是已发布文章列表的游标分页位置。
type PostCursor struct {
	PublishedAt time.Time
	ID          int64
}

// ListParams 对应列表查询；Before 由 service 解析 Cursor 后填充给 store。
type ListParams struct {
	Status   string
	Category string
	Tag      string
	Query    string
	Cursor   string
	Limit    int
	Before   *PostCursor
}

// ListResult 是游标分页结果。
type ListResult struct {
	Items      []PostSummary
	NextCursor string
	Total      int
}
