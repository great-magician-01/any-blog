package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/great-magician-01/any-blog/internal/auth"
	"github.com/great-magician-01/any-blog/internal/config"
	"github.com/great-magician-01/any-blog/internal/db"
	"github.com/great-magician-01/any-blog/internal/httpapi"
	"github.com/great-magician-01/any-blog/internal/uploads"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("配置错误: %v", err)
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
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, cfg.DB.MigrationDSN()); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	password, created, err := auth.EnsureInitialAdmin(ctx, pool)
	if err != nil {
		log.Fatalf("管理员初始化失败: %v", err)
	}
	if created {
		log.Printf("首次启动已初始化管理员\n账号: %s\n密码: %s\n请妥善保存；该密码只在本次创建时显示", auth.InitialAdminUsername, password)
	}

	engine, err := httpapi.New(cfg, pool)
	if err != nil {
		log.Fatalf("服务初始化失败: %v", err)
	}

	maintenanceCtx, stopMaintenance := context.WithCancel(context.Background())
	defer stopMaintenance()
	go runMaintenance(maintenanceCtx, pool, cfg.UploadDir)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		// 常规请求超时收紧；上传与附件 Range 播放在处理器内用 ResponseController 放宽到 15 分钟。
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  90 * time.Second,
	}

	go func() {
		log.Printf("any-blog 启动于 http://127.0.0.1:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("服务启动失败: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("服务关闭异常: %v", err)
	}
}

// runMaintenance 启动时执行一次，之后每 6 小时清理过期会话与无人引用的旧附件。
func runMaintenance(ctx context.Context, pool *pgxpool.Pool, uploadDir string) {
	run := func() {
		opCtx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		if n, err := auth.PurgeExpiredSessions(opCtx, pool); err != nil {
			log.Printf("清理过期会话失败: %v", err)
		} else if n > 0 {
			log.Printf("已清理 %d 个过期会话", n)
		}
		if n, err := uploads.CleanupOrphans(opCtx, pool, uploadDir, 24*time.Hour); err != nil {
			log.Printf("清理孤立附件失败: %v", err)
		} else if n > 0 {
			log.Printf("已清理 %d 个孤立附件", n)
		}
	}
	run()
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}
