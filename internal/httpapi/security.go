package httpapi

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/config"
)

const (
	// 页面自身资源、上传的音视频与白名单内嵌视频；Naive UI / TipTap / KaTeX 需要行内样式。
	contentSecurityPolicy = "default-src 'self'; " +
		"base-uri 'self'; " +
		"object-src 'none'; " +
		"frame-ancestors 'none'; " +
		"form-action 'self'; " +
		"script-src 'self'; " +
		"style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data: https:; " +
		"font-src 'self' data:; " +
		"media-src 'self' https:; " +
		"connect-src 'self'; " +
		"frame-src https://www.youtube.com https://player.bilibili.com https://player.vimeo.com"

	maxLoginBody = 8 << 10
	maxJSONBody  = 2 << 20
)

// securityHeaders 统一补充浏览器侧安全响应头；HSTS 仅在启用 Secure Cookie（HTTPS 部署）时下发。
func securityHeaders(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		if cfg.CookieSecure {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

// noStore 用于 API 响应，避免草稿、账号信息被浏览器或中间缓存留存。
func noStore() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

// originCheck 对写操作做同源校验，作为 SameSite=Lax 之外的 CSRF 纵深防御。
// 非浏览器客户端（无 Origin/Referer）放行；浏览器来源必须与请求 Host 或 ALLOWED_ORIGINS 匹配。
func originCheck(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedOrigins)+1)
	for _, raw := range allowedOrigins {
		u, err := url.Parse(strings.TrimSpace(raw))
		if err == nil && u.Host != "" {
			allowed[comparableHost(u.Host)] = struct{}{}
		}
	}
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		source := c.GetHeader("Origin")
		if source == "" {
			source = c.GetHeader("Referer")
		}
		if source == "" {
			c.Next()
			return
		}
		u, err := url.Parse(source)
		if err != nil || u.Host == "" {
			abortForbiddenOrigin(c)
			return
		}
		host := comparableHost(u.Host)
		if host == comparableHost(c.Request.Host) {
			c.Next()
			return
		}
		if _, ok := allowed[host]; ok {
			c.Next()
			return
		}
		abortForbiddenOrigin(c)
	}
}

func abortForbiddenOrigin(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "请求来源不受信任"})
}

func comparableHost(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	h = strings.TrimSuffix(h, ":443")
	h = strings.TrimSuffix(h, ":80")
	return h
}

// bodyLimit 限制除上传外的 JSON 请求体，避免大请求拖垮内存。
func bodyLimit(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > limit {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{"error": "请求体过大"})
			return
		}
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}
