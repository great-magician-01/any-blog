package httpapi

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// rateLimiter 是进程内固定窗口限流器，适合单实例的个人博客。
// 条目数有上限并在超限时清理过期项，避免随机来源把内存撑大；重启后计数清零。
type rateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	now     func() time.Time
	entries map[string]*rateWindow
}

type rateWindow struct {
	start time.Time
	count int
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		limit:   limit,
		window:  window,
		now:     time.Now,
		entries: make(map[string]*rateWindow),
	}
}

func (l *rateLimiter) allow(key string) bool {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.entries) > 4096 {
		for k, w := range l.entries {
			if now.Sub(w.start) >= l.window {
				delete(l.entries, k)
			}
		}
		if len(l.entries) > 4096 {
			l.entries = make(map[string]*rateWindow)
		}
	}

	w, ok := l.entries[key]
	if !ok || now.Sub(w.start) >= l.window {
		l.entries[key] = &rateWindow{start: now, count: 1}
		return true
	}
	if w.count >= l.limit {
		return false
	}
	w.count++
	return true
}

// combinedRateLimit 同时限制单个来源 IP 和全局限速（防止分布式来源打满 bcrypt / 数据库）。
func combinedRateLimit(perIP, global *rateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ipOK := perIP.allow("ip:" + c.ClientIP())
		globalOK := global.allow("global")
		if !ipOK || !globalOK {
			c.Header("Retry-After", strconv.Itoa(int(perIP.window.Seconds())))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "请求过于频繁，请稍后重试"})
			return
		}
		c.Next()
	}
}
