package httpapi

import (
	"context"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/auth"
	"github.com/great-magician-01/any-blog/internal/config"
	"github.com/great-magician-01/any-blog/internal/posts"
	"github.com/great-magician-01/any-blog/internal/uploads"
	"github.com/jackc/pgx/v5/pgxpool"
)

// New 组装 API 与前端静态资源。除登录与健康检查外，全部接口都要求登录。
func New(cfg *config.Config, pool *pgxpool.Pool) (*gin.Engine, error) {
	uploadHandler, err := uploads.NewHandler(cfg, pool, cfg.UploadAllowed)
	if err != nil {
		return nil, err
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	authSvc := auth.New(pool, cfg.CookieSecure, cfg.SessionDays)
	authHandler := auth.NewHandler(authSvc)
	postHandler := posts.NewHandler(posts.NewRepo(pool))

	api := r.Group("/api")
	api.GET("/health", health(pool))
	api.POST("/auth/login", authHandler.Login)

	secured := api.Group("")
	secured.Use(authSvc.RequireAuth())
	secured.GET("/auth/me", authHandler.Me)
	secured.PATCH("/auth/me", authHandler.UpdateMe)
	secured.POST("/auth/logout", authHandler.Logout)

	secured.GET("/posts", postHandler.List)
	secured.POST("/posts", postHandler.Create)
	secured.GET("/posts/:slug", postHandler.Get)
	secured.PUT("/posts/:id", postHandler.Update)
	secured.DELETE("/posts/:id", postHandler.Delete)
	secured.GET("/categories", postHandler.Categories)
	secured.GET("/tags", postHandler.Tags)
	secured.POST("/preview", postHandler.Preview)
	secured.POST("/uploads", uploadHandler.Upload)

	r.GET("/uploads/*filepath", authSvc.RequireAuth(), uploadHandler.Serve)

	registerStatic(r, cfg.StaticDir)
	return r, nil
}

func health(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "db": "error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"db":     "ok",
			"time":   time.Now().Format(time.RFC3339),
		})
	}
}

func registerStatic(r *gin.Engine, dist string) {
	index := filepath.Join(dist, "index.html")
	if info, err := os.Stat(index); err == nil && !info.IsDir() {
		assets := filepath.Join(dist, "assets")
		r.GET("/assets/*filepath", func(c *gin.Context) {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
			http.StripPrefix("/assets", http.FileServer(http.Dir(assets))).ServeHTTP(c.Writer, c.Request)
		})
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api") || strings.HasPrefix(c.Request.URL.Path, "/uploads") {
				c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
				return
			}
			if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
				c.Status(http.StatusNotFound)
				return
			}
			if serveStatic(c, dist) {
				return
			}
			c.Header("Cache-Control", "no-store")
			c.File(index)
		})
		return
	}

	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
			return
		}
		c.String(http.StatusNotFound, "前端尚未构建：cd web && npm run build")
	})
}

// serveStatic 只允许 dist 目录内的文件，避免路径穿越。
func serveStatic(c *gin.Context, dist string) bool {
	rel := strings.TrimPrefix(path.Clean("/"+c.Request.URL.Path), "/")
	if rel == "" {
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
	c.Header("Cache-Control", "public, max-age=3600")
	c.File(full)
	return true
}
