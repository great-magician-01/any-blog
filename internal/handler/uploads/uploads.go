// Package uploads 提供附件上传与受保护访问的 HTTP 接口。
package uploads

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/handler/httputil"
	"github.com/great-magician-01/any-blog/internal/mapper"
	uploadservice "github.com/great-magician-01/any-blog/internal/service/uploads"
)

const (
	// uploadTimeout / attachmentTimeout 覆盖全局较短的读写超时，仅用于大文件上传与音视频 Range 流式播放。
	uploadTimeout     = 15 * time.Minute
	attachmentTimeout = 15 * time.Minute
)

type Handler struct {
	svc *uploadservice.Service
}

func New(svc *uploadservice.Service) *Handler {
	return &Handler{svc: svc}
}

// Upload 接收图片、音视频与文档附件，校验与落盘委托给 service。
func (h *Handler) Upload(c *gin.Context) {
	extendDeadlines(c, uploadTimeout, true)
	limit := h.svc.MaxBodySize()
	if c.Request.ContentLength > limit {
		httputil.Fail(c, http.StatusRequestEntityTooLarge, "payload_too_large", "文件过大，超出允许的上传大小")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)

	file, err := c.FormFile("file")
	if err != nil {
		if isTooLarge(err) {
			httputil.Fail(c, http.StatusRequestEntityTooLarge, "payload_too_large", "文件过大，超出允许的上传大小")
			return
		}
		httputil.Fail(c, http.StatusBadRequest, "invalid_file", "请选择要上传的文件")
		return
	}

	upload, err := h.svc.Upload(c.Request.Context(), uploadservice.Input{
		Name: file.Filename,
		Size: file.Size,
		Open: func() (io.ReadCloser, error) { return file.Open() },
	})
	if err != nil {
		httputil.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.Upload(upload))
}

// Serve 只允许访问上传目录内的文件，并沿用登录鉴权；显式 Content-Type 保证音视频可拖动播放。
func (h *Handler) Serve(c *gin.Context) {
	extendDeadlines(c, attachmentTimeout, false)
	file, ok := h.svc.Locate(c.Param("filepath"))
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	if file.MimeType != "" {
		c.Header("Content-Type", file.MimeType)
	}
	if file.AttachmentName != "" {
		if disposition := mime.FormatMediaType("attachment", map[string]string{"filename": file.AttachmentName}); disposition != "" {
			c.Header("Content-Disposition", disposition)
		}
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
	c.Header("Cache-Control", "private, max-age=31536000")
	c.File(file.Path)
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
