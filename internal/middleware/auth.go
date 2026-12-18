package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/entity"
)

const (
	SessionCookie = "suiji_session"

	// HTTPS 模式下使用 __Host- 前缀，要求 Secure、Path=/ 且不带 Domain。
	secureCookiePrefix = "__Host-"

	userKey = "user"
)

// Authenticator 按会话令牌解析当前用户，由 service/auth.Service 实现。
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (*entity.User, error)
}

// CookieName 返回当前安全模式下使用的会话 Cookie 名称。
func CookieName(secure bool) string {
	if secure {
		return secureCookiePrefix + SessionCookie
	}
	return SessionCookie
}

// SetSessionCookie 写入会话 Cookie；maxAge 为负时清除 Cookie。
func SetSessionCookie(c *gin.Context, secure bool, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     CookieName(secure),
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		MaxAge:   maxAge,
	})
}

// SessionToken 返回当前请求携带的会话令牌，没有则为空串。
func SessionToken(c *gin.Context, secure bool) string {
	token, err := c.Cookie(CookieName(secure))
	if err != nil {
		return ""
	}
	return token
}

// RequireAuth 保护所有业务接口与受保护的附件访问。
func RequireAuth(auth Authenticator, secure bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := SessionToken(c, secure)
		if token == "" {
			abortJSON(c, http.StatusUnauthorized, "unauthorized", "请先登录")
			return
		}
		user, err := auth.Authenticate(c.Request.Context(), token)
		if err != nil {
			if errors.Is(err, entity.ErrNotFound) {
				SetSessionCookie(c, secure, "", -1)
				abortJSON(c, http.StatusUnauthorized, "unauthorized", "登录已过期")
				return
			}
			log.Printf("校验会话失败: %v", err)
			abortJSON(c, http.StatusInternalServerError, "internal_error", "服务器内部错误，请稍后重试")
			return
		}
		c.Set(userKey, user)
		c.Next()
	}
}

// CurrentUser 返回当前请求已认证的用户；未认证时为 nil。
func CurrentUser(c *gin.Context) *entity.User {
	if v, ok := c.Get(userKey); ok {
		if u, ok := v.(*entity.User); ok {
			return u
		}
	}
	return nil
}

// MustUser 返回 RequireAuth 保证存在的当前用户。
func MustUser(c *gin.Context) *entity.User {
	return c.MustGet(userKey).(*entity.User)
}
