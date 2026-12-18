package uploads

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gabriel-vasile/mimetype"
	"github.com/great-magician-01/any-blog/internal/entity"
)

const (
	mb = 1 << 20

	maxImageSize = 10 * mb
	maxAudioSize = 200 * mb
	maxVideoSize = 200 * mb
	maxFileSize  = 50 * mb

	// sniffLimit 是内容嗅探读取的字节数；Office 文档的目录信息靠后，默认 3KB 不够。
	sniffLimit = 1 << 20
	// bodyOverhead 是 multipart 边界等额外开销的余量。
	bodyOverhead = 1 << 20
)

var (
	// ErrTypeNotAllowed 表示扩展名不在白名单内。
	ErrTypeNotAllowed = errors.New("file type not allowed")
	// ErrTypeMismatch 表示文件的真实内容与扩展名不符。
	ErrTypeMismatch = errors.New("file content does not match extension")
)

func init() {
	mimetype.SetLimit(sniffLimit)
}

type entry struct {
	Ext        string
	Mime       string // 对外提供的 Content-Type
	Kind       entity.UploadKind
	MaxSize    int64
	Prefix     string   // 允许的嗅探 MIME 前缀，如 "audio/"
	ExactMimes []string // 允许的嗅探 MIME 精确值（含库内别名，由 mimetype.Is 判断）
	AllowEmpty bool     // 是否允许 0 字节文件（纯文本）
}

func (e entry) matches(m *mimetype.MIME) bool {
	if e.Prefix != "" && strings.HasPrefix(m.String(), e.Prefix) {
		return true
	}
	for _, want := range e.ExactMimes {
		if m.Is(want) {
			return true
		}
	}
	return false
}

func (e entry) label() string {
	switch e.Kind {
	case entity.KindImage:
		return "图片"
	case entity.KindAudio:
		return "音频"
	case entity.KindVideo:
		return "视频"
	default:
		return "附件"
	}
}

func (e entry) tooLargeMessage() string {
	return fmt.Sprintf("%s不能超过 %dMB", e.label(), e.MaxSize/mb)
}

// registry 是内置的附件白名单；UPLOAD_ALLOWED_EXTS 只能从中收窄，不能扩充。
var registry = []entry{
	// 图片
	{Ext: "jpg", Mime: "image/jpeg", Kind: entity.KindImage, MaxSize: maxImageSize, ExactMimes: []string{"image/jpeg"}},
	{Ext: "png", Mime: "image/png", Kind: entity.KindImage, MaxSize: maxImageSize, ExactMimes: []string{"image/png"}},
	{Ext: "webp", Mime: "image/webp", Kind: entity.KindImage, MaxSize: maxImageSize, ExactMimes: []string{"image/webp"}},
	{Ext: "gif", Mime: "image/gif", Kind: entity.KindImage, MaxSize: maxImageSize, ExactMimes: []string{"image/gif"}},
	// 音频
	{Ext: "mp3", Mime: "audio/mpeg", Kind: entity.KindAudio, MaxSize: maxAudioSize, Prefix: "audio/"},
	{Ext: "m4a", Mime: "audio/mp4", Kind: entity.KindAudio, MaxSize: maxAudioSize, Prefix: "audio/", ExactMimes: []string{"video/mp4"}},
	{Ext: "wav", Mime: "audio/wav", Kind: entity.KindAudio, MaxSize: maxAudioSize, Prefix: "audio/"},
	{Ext: "ogg", Mime: "audio/ogg", Kind: entity.KindAudio, MaxSize: maxAudioSize, Prefix: "audio/"},
	{Ext: "flac", Mime: "audio/flac", Kind: entity.KindAudio, MaxSize: maxAudioSize, Prefix: "audio/"},
	{Ext: "aac", Mime: "audio/aac", Kind: entity.KindAudio, MaxSize: maxAudioSize, Prefix: "audio/"},
	// 视频
	{Ext: "mp4", Mime: "video/mp4", Kind: entity.KindVideo, MaxSize: maxVideoSize, Prefix: "video/"},
	{Ext: "webm", Mime: "video/webm", Kind: entity.KindVideo, MaxSize: maxVideoSize, Prefix: "video/"},
	{Ext: "mov", Mime: "video/quicktime", Kind: entity.KindVideo, MaxSize: maxVideoSize, Prefix: "video/"},
	// 文档与压缩包
	{Ext: "pdf", Mime: "application/pdf", Kind: entity.KindFile, MaxSize: maxFileSize, ExactMimes: []string{"application/pdf"}},
	{Ext: "txt", Mime: "text/plain; charset=utf-8", Kind: entity.KindFile, MaxSize: maxFileSize, ExactMimes: []string{"text/plain"}, AllowEmpty: true},
	{Ext: "md", Mime: "text/markdown; charset=utf-8", Kind: entity.KindFile, MaxSize: maxFileSize, ExactMimes: []string{"text/plain", "text/markdown"}, AllowEmpty: true},
	{Ext: "doc", Mime: "application/msword", Kind: entity.KindFile, MaxSize: maxFileSize, ExactMimes: []string{"application/msword"}},
	{Ext: "docx", Mime: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", Kind: entity.KindFile, MaxSize: maxFileSize, ExactMimes: []string{"application/vnd.openxmlformats-officedocument.wordprocessingml.document"}},
	{Ext: "xls", Mime: "application/vnd.ms-excel", Kind: entity.KindFile, MaxSize: maxFileSize, ExactMimes: []string{"application/vnd.ms-excel"}},
	{Ext: "xlsx", Mime: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", Kind: entity.KindFile, MaxSize: maxFileSize, ExactMimes: []string{"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"}},
	{Ext: "ppt", Mime: "application/vnd.ms-powerpoint", Kind: entity.KindFile, MaxSize: maxFileSize, ExactMimes: []string{"application/vnd.ms-powerpoint"}},
	{Ext: "pptx", Mime: "application/vnd.openxmlformats-officedocument.presentationml.presentation", Kind: entity.KindFile, MaxSize: maxFileSize, ExactMimes: []string{"application/vnd.openxmlformats-officedocument.presentationml.presentation"}},
	{Ext: "zip", Mime: "application/zip", Kind: entity.KindFile, MaxSize: maxFileSize, ExactMimes: []string{"application/zip"}},
}

var extAliases = map[string]string{
	"jpeg": "jpg",
}

// whitelist 是当前生效的上传白名单。
type whitelist struct {
	entries map[string]entry
	order   []string
	maxSize int64
}

func newWhitelist(configured []string) (*whitelist, error) {
	w := &whitelist{entries: make(map[string]entry)}
	if len(configured) == 0 {
		for _, e := range registry {
			w.add(e)
		}
		return w, nil
	}

	byExt := make(map[string]entry, len(registry))
	for _, e := range registry {
		byExt[e.Ext] = e
	}
	for _, raw := range configured {
		ext := NormalizeExt(raw)
		if ext == "" {
			continue
		}
		e, ok := byExt[ext]
		if !ok {
			return nil, fmt.Errorf("UPLOAD_ALLOWED_EXTS 包含不支持的类型 %q；可选：%s", strings.TrimSpace(raw), strings.Join(SupportedExts(), "、"))
		}
		if _, dup := w.entries[ext]; dup {
			continue
		}
		w.add(e)
	}
	if len(w.entries) == 0 {
		return nil, errors.New("UPLOAD_ALLOWED_EXTS 不能为空")
	}
	return w, nil
}

func (w *whitelist) add(e entry) {
	w.entries[e.Ext] = e
	w.order = append(w.order, e.Ext)
	if e.MaxSize > w.maxSize {
		w.maxSize = e.MaxSize
	}
}

func (w *whitelist) lookup(ext string) (entry, bool) {
	e, ok := w.entries[NormalizeExt(ext)]
	return e, ok
}

func (w *whitelist) validate(ext string, m *mimetype.MIME, size int64) (entry, error) {
	e, ok := w.lookup(ext)
	if !ok {
		return entry{}, ErrTypeNotAllowed
	}
	if e.AllowEmpty && size == 0 {
		return e, nil
	}
	if !e.matches(m) {
		return entry{}, ErrTypeMismatch
	}
	return e, nil
}

func (w *whitelist) allowedExts() []string {
	return append([]string(nil), w.order...)
}

func (w *whitelist) notAllowedMessage() string {
	return "不支持的文件类型，只能上传：" + strings.Join(w.order, "、")
}

func (w *whitelist) maxBodySize() int64 {
	return w.maxSize + bodyOverhead
}

// NormalizeExt 统一扩展名格式：小写、去掉前导点，并合并 jpeg -> jpg 等别名。
func NormalizeExt(raw string) string {
	ext := strings.ToLower(strings.TrimSpace(raw))
	ext = strings.TrimPrefix(ext, ".")
	if alias, ok := extAliases[ext]; ok {
		ext = alias
	}
	return ext
}

// SupportedExts 返回内置白名单支持的全部扩展名。
func SupportedExts() []string {
	exts := make([]string, 0, len(registry))
	for _, e := range registry {
		exts = append(exts, e.Ext)
	}
	return exts
}

// mimeForExt 按内置表返回扩展名对应的 Content-Type（不受当前白名单收窄影响，旧文件也能正确回放）。
func mimeForExt(ext string) (string, bool) {
	normalized := NormalizeExt(ext)
	for _, e := range registry {
		if e.Ext == normalized {
			return e.Mime, true
		}
	}
	return "", false
}

// kindForExt 按内置表返回扩展名对应的附件分类。
func kindForExt(ext string) (entity.UploadKind, bool) {
	normalized := NormalizeExt(ext)
	for _, e := range registry {
		if e.Ext == normalized {
			return e.Kind, true
		}
	}
	return "", false
}

// extFromFilename 取文件名扩展名。
func extFromFilename(name string) string {
	return NormalizeExt(filepath.Ext(name))
}
