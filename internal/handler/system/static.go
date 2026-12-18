package system

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/handler/httputil"
)

// RegisterStatic 托管前端构建产物（web/dist）与 SPA 回退；未构建时给出构建提示。
func RegisterStatic(r *gin.Engine, dist string) {
	index := filepath.Join(dist, "index.html")
	if info, err := os.Stat(index); err == nil && !info.IsDir() {
		assets := filepath.Join(dist, "assets")
		r.GET("/assets/*filepath", func(c *gin.Context) {
			if !serveFromDir(c, assets, c.Param("filepath"), "public, max-age=31536000, immutable") {
				c.Status(http.StatusNotFound)
			}
		})
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api") || strings.HasPrefix(c.Request.URL.Path, "/uploads") {
				httputil.Fail(c, http.StatusNotFound, "not_found", "接口不存在")
				return
			}
			if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
				c.Status(http.StatusNotFound)
				return
			}
			if serveFromDir(c, dist, c.Request.URL.Path, "public, max-age=3600") {
				return
			}
			c.Header("Cache-Control", "no-store")
			c.File(index)
		})
		return
	}

	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api") {
			httputil.Fail(c, http.StatusNotFound, "not_found", "接口不存在")
			return
		}
		c.String(http.StatusNotFound, "前端尚未构建：cd web && npm run build")
	})
}

// serveFromDir 只允许访问目录内的普通文件，不列目录，也避免路径穿越。
func serveFromDir(c *gin.Context, dist, rel, cacheControl string) bool {
	rel = strings.TrimPrefix(path.Clean("/"+rel), "/")
	if rel == "" || strings.Contains(rel, "..") {
		return false
	}
	base, err := filepath.Abs(dist)
	if err != nil {
		return false
	}
	full, err := filepath.Abs(filepath.Join(base, filepath.FromSlash(rel)))
	if err != nil || !strings.HasPrefix(full, base+string(os.PathSeparator)) {
		return false
	}
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		return false
	}
	c.Header("Cache-Control", cacheControl)
	c.File(full)
	return true
}
