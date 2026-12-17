package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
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
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("TRUSTED_PROXIES 配置不合法: %w", err)
	}
	r.Use(gin.Logger(), gin.Recovery(), securityHeaders(cfg))

	authSvc := auth.New(pool, cfg.CookieSecure, cfg.SessionDays)
	authHandler := auth.NewHandler(authSvc)
	postHandler := posts.NewHandler(posts.NewRepo(pool))

	loginPerIP := newRateLimiter(10, time.Minute)
	loginGlobal := newRateLimiter(60, time.Minute)
	healthPerIP := newRateLimiter(30, time.Minute)
	healthGlobal := newRateLimiter(120, time.Minute)

	api := r.Group("/api", noStore(), originCheck(cfg.AllowedOrigins))
	api.GET("/health", combinedRateLimit(healthPerIP, healthGlobal), health(pool))
	api.POST("/auth/login",
		combinedRateLimit(loginPerIP, loginGlobal),
		bodyLimit(maxLoginBody),
		authHandler.Login,
	)

	secured := api.Group("", authSvc.RequireAuth(), bodyLimit(maxJSONBody))
	secured.GET("/auth/me", authHandler.Me)
	secured.PATCH("/auth/me", authHandler.UpdateMe)
	secured.PATCH("/auth/password", authHandler.ChangePassword)
	secured.POST("/auth/logout", authHandler.Logout)

	secured.GET("/posts", postHandler.List)
	secured.POST("/posts", postHandler.Create)
	secured.GET("/posts/:slug", postHandler.Get)
	secured.PUT("/posts/:id", postHandler.Update)
	secured.DELETE("/posts/:id", postHandler.Delete)
	secured.GET("/categories", postHandler.Categories)
	secured.GET("/tags", postHandler.Tags)
	secured.POST("/preview", postHandler.Preview)

	// 上传走 multipart，处理器内按白名单单独限制请求体大小，不套用 JSON 的 2MB 上限。
	api.POST("/uploads", authSvc.RequireAuth(), uploadHandler.Upload)

	r.GET("/uploads/*filepath", authSvc.RequireAuth(), uploadHandler.Serve)

	registerStatic(r, cfg.StaticDir)
	return r, nil
}

// health 供容器健康检查使用；结果缓存 5 秒，避免匿名请求频繁打数据库。
func health(pool *pgxpool.Pool) gin.HandlerFunc {
	var mu sync.Mutex
	var checkedAt time.Time
	var ok bool
	return func(c *gin.Context) {
		mu.Lock()
		if checkedAt.IsZero() || time.Since(checkedAt) >= 5*time.Second {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			ok = pool.Ping(ctx) == nil
			cancel()
			checkedAt = time.Now()
		}
		healthy := ok
		mu.Unlock()
		if !healthy {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "db": "error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "db": "ok"})
	}
}

func registerStatic(r *gin.Engine, dist string) {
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
				c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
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
			c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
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
