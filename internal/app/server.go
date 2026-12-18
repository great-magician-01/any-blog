// Package app 负责启动装配：配置、数据库、迁移、服务、HTTP 服务与后台维护任务。
package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/great-magician-01/any-blog/internal/api"
	"github.com/great-magician-01/any-blog/internal/config"
	"github.com/great-magician-01/any-blog/internal/db"
	authservice "github.com/great-magician-01/any-blog/internal/service/auth"
	postservice "github.com/great-magician-01/any-blog/internal/service/posts"
	uploadservice "github.com/great-magician-01/any-blog/internal/service/uploads"
)

// Run 加载配置并启动服务，直到收到终止信号后优雅退出。
func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("配置错误: %w", err)
	}
	if !cfg.CookieSecure {
		log.Printf("警告: COOKIE_SECURE=false，会话 Cookie 会通过明文 HTTP 发送；仅限本地开发，公网部署请设为 true")
	}
	if strings.EqualFold(strings.TrimSpace(cfg.DB.SSLMode), "disable") {
		log.Printf("警告: DB_SSLMODE=disable，应用与数据库之间的连接未加密；生产环境请使用 require 或 verify-full")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("数据库初始化失败: %w", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, cfg.DB.MigrationDSN()); err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	authSvc := authservice.New(authservice.NewStore(pool), cfg.SessionDays)
	if err := ensureInitialAdmin(ctx, authSvc, os.Stdout); err != nil {
		return err
	}
	postSvc := postservice.New(postservice.NewStore(pool))
	uploadSvc, err := uploadservice.New(uploadservice.NewStore(pool), cfg.UploadDir, cfg.UploadAllowed)
	if err != nil {
		return fmt.Errorf("服务初始化失败: %w", err)
	}

	server, err := api.New(api.Deps{
		Config:  cfg,
		Pinger:  pool,
		Auth:    authSvc,
		Posts:   postSvc,
		Uploads: uploadSvc,
	})
	if err != nil {
		return fmt.Errorf("服务初始化失败: %w", err)
	}

	maintenanceCtx, stopMaintenance := context.WithCancel(context.Background())
	defer stopMaintenance()
	go runMaintenance(maintenanceCtx, authSvc, uploadSvc)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		// 常规请求超时收紧；上传与附件 Range 播放在处理器内用 ResponseController 放宽到 15 分钟。
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  90 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		log.Printf("any-blog 启动于 http://127.0.0.1:%s", cfg.Port)
		serveErr <- srv.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(quit)

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("服务启动失败: %w", err)
		}
		return nil
	case <-quit:
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("服务关闭异常: %v", err)
	}
	return nil
}
