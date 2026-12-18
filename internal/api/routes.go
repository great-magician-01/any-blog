package api

import (
	"time"

	"github.com/great-magician-01/any-blog/internal/middleware"
	authservice "github.com/great-magician-01/any-blog/internal/service/auth"
)

func (s *Server) routes(auth *authservice.Service) {
	requireAuth := middleware.RequireAuth(auth, s.cfg.CookieSecure)

	loginPerIP := middleware.NewLimiter(10, time.Minute)
	loginGlobal := middleware.NewLimiter(60, time.Minute)
	healthPerIP := middleware.NewLimiter(30, time.Minute)
	healthGlobal := middleware.NewLimiter(120, time.Minute)

	api := s.engine.Group("/api", middleware.NoStore(), middleware.OriginCheck(s.cfg.AllowedOrigins))
	api.GET("/health", middleware.CombinedRateLimit(healthPerIP, healthGlobal), s.system.Health)
	api.POST("/auth/login",
		middleware.CombinedRateLimit(loginPerIP, loginGlobal),
		middleware.BodyLimit(maxLoginBody),
		s.auth.Login,
	)

	secured := api.Group("", requireAuth, middleware.BodyLimit(maxJSONBody))
	secured.GET("/auth/me", s.auth.Me)
	secured.POST("/auth/me", s.auth.UpdateMe)
	secured.POST("/auth/password", s.auth.ChangePassword)
	secured.POST("/auth/logout", s.auth.Logout)

	secured.GET("/posts", s.posts.List)
	secured.POST("/posts", s.posts.Create)
	secured.GET("/posts/:slug", s.posts.Get)
	secured.POST("/posts/:id", s.posts.Update)
	secured.POST("/posts/:id/delete", s.posts.Delete)
	secured.GET("/categories", s.posts.Categories)
	secured.GET("/tags", s.posts.Tags)
	secured.POST("/preview", s.posts.Preview)

	// 上传走 multipart，处理器内按白名单单独限制请求体大小，不套用 JSON 的 2MB 上限。
	api.POST("/uploads", requireAuth, s.uploads.Upload)

	s.engine.GET("/uploads/*filepath", requireAuth, s.uploads.Serve)
}
