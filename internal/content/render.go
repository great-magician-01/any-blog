package content

import (
	"bytes"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
)

var (
	markdown = goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(goldmarkhtml.WithUnsafe()),
	)
	sanitizer = newSanitizer()

	tagPattern       = regexp.MustCompile(`(?s)<[^>]*>`)
	spacePattern     = regexp.MustCompile(`\s+`)
	mdImagePattern   = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)`)
	htmlImagePattern = regexp.MustCompile(`(?i)<img[^>]+src="([^"]+)"`)
	firstParagraph   = regexp.MustCompile(`(?s)<p[^>]*>(.*?)</p>`)
	iframeSrcPattern = regexp.MustCompile(`^https://(www\.youtube\.com/embed/|player\.bilibili\.com/player\.html|player\.vimeo\.com/video/)`)
	slugPattern      = regexp.MustCompile(`[^a-z0-9]+`)
	multiDash        = regexp.MustCompile(`-+`)
	iframeTag        = regexp.MustCompile(`(?i)<iframe\b`)
)

const iframeSandbox = `sandbox="allow-scripts allow-same-origin allow-presentation"`

func newSanitizer() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowStandardURLs()
	p.AllowRelativeURLs(true)

	p.AllowElements(
		"p", "br", "hr", "h1", "h2", "h3", "h4", "h5", "h6",
		"strong", "b", "em", "i", "u", "s", "del", "mark", "sub", "sup",
		"blockquote", "pre", "code", "ul", "ol", "li", "dl", "dt", "dd",
		"table", "thead", "tbody", "tfoot", "tr", "th", "td", "caption", "colgroup", "col",
		"figure", "figcaption", "img", "a", "span", "div", "label", "input", "iframe",
		"audio", "video", "source",
	)

	p.AllowAttrs("href", "title", "target").OnElements("a")
	p.AllowAttrs("src", "alt", "title", "width", "height", "loading").OnElements("img")
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^language-[a-zA-Z0-9_+-]+$`)).OnElements("code")
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^(task-list|contains-task-list)$`)).OnElements("ul")
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^task-list-item$`)).OnElements("li")
	p.AllowAttrs("type").Matching(regexp.MustCompile(`^checkbox$`)).OnElements("input")
	p.AllowAttrs("checked", "disabled").OnElements("input")
	p.AllowAttrs("colspan", "rowspan", "align").OnElements("th", "td")
	p.AllowAttrs("data-type", "data-checked").OnElements("ul", "li")

	p.AllowAttrs("width", "height", "title", "allow", "allowfullscreen", "frameborder", "loading", "referrerpolicy").OnElements("iframe")
	p.AllowAttrs("src").Matching(iframeSrcPattern).OnElements("iframe")

	// 上传的音视频附件：src 由 bluemonday 的 URL 策略校验，controls 等属性用于原生播放器。
	p.AllowAttrs("src", "controls", "width", "height", "playsinline", "loop", "muted", "title").OnElements("video")
	p.AllowAttrs("preload").Matching(regexp.MustCompile("^(none|metadata|auto)$")).OnElements("audio", "video")
	p.AllowAttrs("poster").Matching(regexp.MustCompile("^(https?://|/)")).OnElements("video")
	p.AllowAttrs("src", "controls", "loop", "muted", "title").OnElements("audio")
	p.AllowAttrs("src", "type").OnElements("source")

	// 自动为链接补上 rel="nofollow noreferrer"，避免 reverse tabnabbing 并减少 Referer 泄露。
	p.RequireNoFollowOnLinks(true)
	p.RequireNoReferrerOnLinks(true)
	return p
}

// RenderMarkdown 把 Markdown 渲染成安全的 HTML。
func RenderMarkdown(src string) string {
	if strings.TrimSpace(src) == "" {
		return ""
	}
	var buf bytes.Buffer
	if err := markdown.Convert([]byte(src), &buf); err != nil {
		return ""
	}
	return SanitizeHTML(buf.String())
}

// SanitizeHTML 清洗富文本编辑器产出的 HTML，并给保留的 iframe 统一加上 sandbox。
func SanitizeHTML(src string) string {
	return hardenIframes(normalizeTaskLists(sanitizer.Sanitize(src)))
}

// hardenIframes 给白名单内嵌视频注入固定 sandbox，不保留调用方传入的 sandbox 属性。
func hardenIframes(htmlContent string) string {
	return iframeTag.ReplaceAllString(htmlContent, "<iframe "+iframeSandbox)
}

// PlainText 去掉标签并反转义，用于摘要与阅读时长。
func PlainText(src string) string {
	text := tagPattern.ReplaceAllString(src, " ")
	text = html.UnescapeString(text)
	return strings.TrimSpace(spacePattern.ReplaceAllString(text, " "))
}

// Excerpt 优先使用 HTML 正文，取前 limit 个字符。
func Excerpt(md, htmlContent string, limit int) string {
	source := htmlContent
	if strings.TrimSpace(source) == "" {
		source = RenderMarkdown(md)
	}
	text := PlainText(source)
	// 优先取正文第一段，避免把标题、表格、公式混进摘要。
	if match := firstParagraph.FindStringSubmatch(source); len(match) == 2 {
		if paragraph := PlainText(match[1]); paragraph != "" {
			text = paragraph
		}
	}
	if limit <= 0 {
		return text
	}
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)
	return strings.TrimSpace(string(runes[:limit])) + "…"
}

// ReadingMinutes 按每分钟 400 字估算，最少 1 分钟。
func ReadingMinutes(md, htmlContent string) int {
	source := htmlContent
	if strings.TrimSpace(source) == "" {
		source = RenderMarkdown(md)
	}
	n := utf8.RuneCountInString(PlainText(source))
	minutes := (n + 399) / 400
	if minutes < 1 {
		return 1
	}
	return minutes
}

// FirstImage 从正文里取第一张图，没有则返回空串（前端会渲染标题封面）。
func FirstImage(md, htmlContent string) string {
	if m := mdImagePattern.FindStringSubmatch(md); len(m) == 2 {
		return m[1]
	}
	if m := htmlImagePattern.FindStringSubmatch(htmlContent); len(m) == 2 {
		return m[1]
	}
	if m := htmlImagePattern.FindStringSubmatch(RenderMarkdown(md)); len(m) == 2 {
		return m[1]
	}
	return ""
}

// ASCII 部分转成 slug；中文标题会得到空串。
func asciiSlug(title string) string {
	s := strings.ToLower(strings.TrimSpace(title))
	s = slugPattern.ReplaceAllString(s, "-")
	s = multiDash.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	return s
}

// NewPostSlug 生成稳定、可读的文章地址。
func NewPostSlug(title string) string {
	base := asciiSlug(title)
	if base == "" {
		base = "note"
	}
	return fmt.Sprintf("%s-%s-%s", base, time.Now().Format("20060102"), randHex(3))
}

// TagSlug 供中文标签使用：ASCII 名称走可读 slug，其余用名称哈希，保证同名同 slug。
func TagSlug(name string) string {
	if s := asciiSlug(name); s != "" {
		return s
	}
	sum := sha1.Sum([]byte(name))
	return "tag-" + hex.EncodeToString(sum[:4])
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())[:n*2]
	}
	return hex.EncodeToString(b)
}
