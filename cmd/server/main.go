package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/great-magician-01/any-blog/internal/auth"
	"github.com/great-magician-01/any-blog/internal/config"
	"github.com/great-magician-01/any-blog/internal/db"
	"github.com/great-magician-01/any-blog/internal/httpapi"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("配置错误: %v", err)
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

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		// 附件（尤其是音视频）上传耗时较长，音视频拖动播放也会发起多次 Range 请求。
		ReadTimeout:  10 * time.Minute,
		WriteTimeout: 10 * time.Minute,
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
