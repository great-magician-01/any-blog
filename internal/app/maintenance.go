package app

import (
	"context"
	"log"
	"time"

	authservice "github.com/great-magician-01/any-blog/internal/service/auth"
	uploadservice "github.com/great-magician-01/any-blog/internal/service/uploads"
)

// runMaintenance 启动时执行一次，之后每 6 小时清理过期会话与无人引用的旧附件。
func runMaintenance(ctx context.Context, authSvc *authservice.Service, uploadSvc *uploadservice.Service) {
	run := func() {
		opCtx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		if n, err := authSvc.PurgeExpiredSessions(opCtx); err != nil {
			log.Printf("清理过期会话失败: %v", err)
		} else if n > 0 {
			log.Printf("已清理 %d 个过期会话", n)
		}
		if n, err := uploadSvc.CleanupOrphans(opCtx, 24*time.Hour); err != nil {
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
