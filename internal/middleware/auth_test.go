package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/entity"
)

func TestCookieNamePrefersHostPrefixWhenSecure(t *testing.T) {
	if got := CookieName(true); got != "__Host-"+SessionCookie {
		t.Fatalf("secure cookie name = %q", got)
	}
	if got := CookieName(false); got != SessionCookie {
		t.Fatalf("insecure cookie name = %q", got)
	}
}

type fakeAuthenticator struct {
	user *entity.User
	err  error
}

func (f fakeAuthenticator) Authenticate(context.Context, string) (*entity.User, error) {
	return f.user, f.err
}

func TestRequireAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	user := &entity.User{ID: 7, Username: "admin", DisplayName: "随记"}

	okRouter := gin.New()
	okRouter.GET("/x", RequireAuth(fakeAuthenticator{user: user}, false), func(c *gin.Context) {
		if CurrentUser(c) != user || MustUser(c) != user {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Status(http.StatusNoContent)
	})

	// 缺少 Cookie
	rec := httptest.NewRecorder()
	okRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing cookie status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "请先登录") {
		t.Fatalf("missing cookie body = %s", rec.Body.String())
	}

	// 有效 Cookie
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookie, Value: "token"})
	rec = httptest.NewRecorder()
	okRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("valid session status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// 过期会话：401 且清除 Cookie
	expiredRouter := gin.New()
	expiredRouter.GET("/x", RequireAuth(fakeAuthenticator{err: entity.ErrNotFound}, true), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.AddCookie(&http.Cookie{Name: CookieName(true), Value: "token"})
	rec = httptest.NewRecorder()
	expiredRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired session status = %d", rec.Code)
	}
	if cookie := rec.Header().Get("Set-Cookie"); !strings.Contains(cookie, "Max-Age=0") {
		t.Fatalf("expired session should clear cookie, Set-Cookie = %q", cookie)
	}
}
