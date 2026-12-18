// Package api 组装 HTTP 传输层并注册全部后端路由。
package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/config"
	authhandler "github.com/great-magician-01/any-blog/internal/handler/auth"
	postshandler "github.com/great-magician-01/any-blog/internal/handler/posts"
	systemhandler "github.com/great-magician-01/any-blog/internal/handler/system"
	uploadhandler "github.com/great-magician-01/any-blog/internal/handler/uploads"
	"github.com/great-magician-01/any-blog/internal/middleware"
	authservice "github.com/great-magician-01/any-blog/internal/service/auth"
	postservice "github.com/great-magician-01/any-blog/internal/service/posts"
	uploadservice "github.com/great-magician-01/any-blog/internal/service/uploads"
)

// Deps 是组装 HTTP 服务所需的应用依赖。
type Deps struct {
	Config  *config.Config
	Pinger  systemhandler.Pinger
	Auth    *authservice.Service
	Posts   *postservice.Service
	Uploads *uploadservice.Service
}

// Server 持有 Gin 引擎与各领域 handler。
type Server struct {
	engine  *gin.Engine
	cfg     *config.Config
	auth    *authhandler.Handler
	posts   *postshandler.Handler
	uploads *uploadhandler.Handler
	system  *systemhandler.Handler
}

const (
	maxLoginBody = 8 << 10
	maxJSONBody  = 2 << 20
)

// New 组装 API 与前端静态资源。除登录与健康检查外，全部接口都要求登录。
func New(deps Deps) (*Server, error) {
	engine := gin.New()
	if err := engine.SetTrustedProxies(deps.Config.TrustedProxies); err != nil {
		return nil, fmt.Errorf("TRUSTED_PROXIES 配置不合法: %w", err)
	}
	engine.Use(gin.Logger(), gin.Recovery(), middleware.SecurityHeaders(deps.Config))

	s := &Server{
		engine:  engine,
		cfg:     deps.Config,
		auth:    authhandler.New(deps.Auth, deps.Config.CookieSecure),
		posts:   postshandler.New(deps.Posts),
		uploads: uploadhandler.New(deps.Uploads),
		system:  systemhandler.New(deps.Pinger),
	}
	s.routes(deps.Auth)
	systemhandler.RegisterStatic(engine, deps.Config.StaticDir)
	return s, nil
}

// Handler 返回可直接交给 http.Server 的处理器。
func (s *Server) Handler() http.Handler { return s.engine }
