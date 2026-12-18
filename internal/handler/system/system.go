// Package system 提供健康检查与前端静态资源托管。
package system

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Pinger 由数据库连接池实现。
type Pinger interface {
	Ping(ctx context.Context) error
}

// Handler 提供非业务接口。
type Handler struct {
	pinger    Pinger
	mu        sync.Mutex
	checkedAt time.Time
	ok        bool
}

func New(pinger Pinger) *Handler {
	return &Handler{pinger: pinger}
}

// Health 供容器健康检查使用；结果缓存 5 秒，避免匿名请求频繁打数据库。
func (h *Handler) Health(c *gin.Context) {
	h.mu.Lock()
	if h.checkedAt.IsZero() || time.Since(h.checkedAt) >= 5*time.Second {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		h.ok = h.pinger.Ping(ctx) == nil
		cancel()
		h.checkedAt = time.Now()
	}
	healthy := h.ok
	h.mu.Unlock()
	if !healthy {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "db": "error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "db": "ok"})
}
