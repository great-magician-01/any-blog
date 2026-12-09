package uploads

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxSize = 10 << 20

var allowed = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

type Handler struct {
	cfg  *config.Config
	pool *pgxpool.Pool
}

func NewHandler(cfg *config.Config, pool *pgxpool.Pool) *Handler {
	return &Handler{cfg: cfg, pool: pool}
}

// Upload 接收编辑器里的图片，落到本地卷并记录路径。
func (h *Handler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择图片"})
		return
	}
	if file.Size > maxSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "图片不能超过 10MB"})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取图片失败"})
		return
	}
	head := make([]byte, 512)
	n, _ := f.Read(head)
	_ = f.Close()

	mime := http.DetectContentType(head[:n])
	ext, ok := allowed[mime]
	if !ok {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "只支持 JPG / PNG / WebP / GIF"})
		return
	}

	now := time.Now()
	sub := filepath.Join(now.Format("2006"), now.Format("01"))
	dir := filepath.Join(h.cfg.UploadDir, sub)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建目录失败"})
		return
	}

	name := randHex(8) + ext
	if err := c.SaveUploadedFile(file, filepath.Join(dir, name)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存图片失败"})
		return
	}

	url := "/uploads/" + now.Format("2006") + "/" + now.Format("01") + "/" + name
	if _, err := h.pool.Exec(c.Request.Context(),
		"INSERT INTO uploads (path, mime, size) VALUES ($1, $2, $3)", url, mime, file.Size,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "记录图片失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"url": url})
}

// Serve 只允许访问上传目录内的文件，并沿用登录鉴权。
func (h *Handler) Serve(c *gin.Context) {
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
	c.Header("Cache-Control", "private, max-age=31536000")
	c.File(full)
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("150405.000000")
	}
	return hex.EncodeToString(b)
}
