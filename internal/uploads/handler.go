package uploads

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/config"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// execer 只依赖上传记录写入，便于在测试里替换。
type execer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

type Handler struct {
	cfg *config.Config
	db  execer
	wl  *whitelist
}

const (
	// uploadTimeout / attachmentTimeout 覆盖全局较短的读写超时，仅用于大文件上传与音视频 Range 流式播放。
	uploadTimeout     = 15 * time.Minute
	attachmentTimeout = 15 * time.Minute
)

// NewHandler 按白名单配置构造上传处理器；allowedExts 为空时使用内置完整白名单。
func NewHandler(cfg *config.Config, pool *pgxpool.Pool, allowedExts []string) (*Handler, error) {
	return newHandler(cfg, pool, allowedExts)
}

func newHandler(cfg *config.Config, db execer, allowedExts []string) (*Handler, error) {
	wl, err := newWhitelist(allowedExts)
	if err != nil {
		return nil, err
	}
	return &Handler{cfg: cfg, db: db, wl: wl}, nil
}

// Upload 接收图片、音视频与文档附件，按白名单校验真实内容后落到本地卷并记录路径。
func (h *Handler) Upload(c *gin.Context) {
	extendDeadlines(c, uploadTimeout, true)
	limit := h.wl.maxBodySize()
	if c.Request.ContentLength > limit {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "文件过大，超出允许的上传大小"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)

	file, err := c.FormFile("file")
	if err != nil {
		if isTooLarge(err) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "文件过大，超出允许的上传大小"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要上传的文件"})
		return
	}

	ext := extFromFilename(file.Filename)
	e, ok := h.wl.lookup(ext)
	if !ok {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": h.wl.notAllowedMessage()})
		return
	}
	if file.Size > e.MaxSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": e.tooLargeMessage()})
		return
	}

	detected, err := detectMIME(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取文件失败"})
		return
	}
	if _, err := h.wl.validate(ext, detected, file.Size); err != nil {
		if errors.Is(err, ErrTypeMismatch) {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "文件内容与扩展名不符，请确认上传的是真实的 ." + ext + " 文件"})
			return
		}
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": h.wl.notAllowedMessage()})
		return
	}

	now := time.Now()
	sub := filepath.Join(now.Format("2006"), now.Format("01"))
	dir := filepath.Join(h.cfg.UploadDir, sub)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建目录失败"})
		return
	}

	name := randHex(8) + "." + ext
	target := filepath.Join(dir, name)
	if err := c.SaveUploadedFile(file, target); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存文件失败"})
		return
	}

	url := "/uploads/" + now.Format("2006") + "/" + now.Format("01") + "/" + name
	if _, err := h.db.Exec(c.Request.Context(),
		"INSERT INTO uploads (path, mime, size) VALUES ($1, $2, $3)", url, e.Mime, file.Size,
	); err != nil {
		_ = os.Remove(target)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "记录文件失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"url":  url,
		"mime": e.Mime,
		"kind": e.Kind,
		"name": originalName(file.Filename),
		"size": file.Size,
	})
}

// Serve 只允许访问上传目录内的文件，并沿用登录鉴权；显式 Content-Type 保证音视频可拖动播放。
func (h *Handler) Serve(c *gin.Context) {
	extendDeadlines(c, attachmentTimeout, false)
	rel := strings.TrimPrefix(path.Clean("/"+c.Param("filepath")), "/")
	if rel == "" || strings.Contains(rel, "..") {
		c.Status(http.StatusNotFound)
		return
	}
	full := filepath.Join(h.cfg.UploadDir, filepath.FromSlash(rel))
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		c.Status(http.StatusNotFound)
		return
	}
	ext := filepath.Ext(rel)
	if mimeType, ok := mimeForExt(ext); ok {
		c.Header("Content-Type", mimeType)
	}
	if kind, ok := kindForExt(ext); ok && kind == KindFile {
		if disposition := mime.FormatMediaType("attachment", map[string]string{"filename": path.Base(rel)}); disposition != "" {
			c.Header("Content-Disposition", disposition)
		}
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
	c.Header("Cache-Control", "private, max-age=31536000")
	c.File(full)
}

func detectMIME(file *multipart.FileHeader) (*mimetype.MIME, error) {
	f, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return mimetype.DetectReader(f)
}

func extendDeadlines(c *gin.Context, timeout time.Duration, read bool) {
	rc := http.NewResponseController(c.Writer)
	if read {
		_ = rc.SetReadDeadline(time.Now().Add(timeout))
	}
	_ = rc.SetWriteDeadline(time.Now().Add(timeout))
}

func isTooLarge(err error) bool {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		return true
	}
	return strings.Contains(err.Error(), "request body too large")
}

func originalName(raw string) string {
	name := path.Base(strings.ReplaceAll(raw, "\\", "/"))
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == "/" {
		return "附件"
	}
	runes := []rune(name)
	if len(runes) > 160 {
		name = string(runes[:160])
	}
	return name
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("150405.000000")
	}
	return hex.EncodeToString(b)
}
