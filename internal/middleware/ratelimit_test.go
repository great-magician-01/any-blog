package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimiterWindow(t *testing.T) {
	now := time.Unix(1000, 0)
	l := NewLimiter(2, time.Minute)
	l.now = func() time.Time { return now }
	if !l.Allow("a") || !l.Allow("a") {
		t.Fatal("first two requests should pass")
	}
	if l.Allow("a") {
		t.Fatal("third request in window should be limited")
	}
	if !l.Allow("b") {
		t.Fatal("other key should have its own budget")
	}
	now = now.Add(time.Minute)
	if !l.Allow("a") {
		t.Fatal("new window should allow again")
	}
}

func TestCombinedRateLimitUsesTrustedProxyClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := r.SetTrustedProxies([]string{"10.0.0.1"}); err != nil {
		t.Fatalf("SetTrustedProxies: %v", err)
	}
	perIP := NewLimiter(1, time.Minute)
	global := NewLimiter(100, time.Minute)
	r.POST("/login", CombinedRateLimit(perIP, global), func(c *gin.Context) {
		c.String(http.StatusOK, c.ClientIP())
	})
	do := func(remote, xff string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = remote
		if xff != "" {
			req.Header.Set("X-Forwarded-For", xff)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	rec := do("10.0.0.1:1234", "203.0.113.1")
	if rec.Code != http.StatusOK || rec.Body.String() != "203.0.113.1" {
		t.Fatalf("trusted proxy client 1: %d %q", rec.Code, rec.Body.String())
	}
	rec = do("10.0.0.1:1234", "203.0.113.2")
	if rec.Code != http.StatusOK || rec.Body.String() != "203.0.113.2" {
		t.Fatalf("trusted proxy client 2: %d %q", rec.Code, rec.Body.String())
	}
	rec = do("10.0.0.1:1234", "203.0.113.1")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("repeated client should be limited: %d %q", rec.Code, rec.Body.String())
	}

	rec = do("198.51.100.7:1111", "203.0.113.9")
	if rec.Code != http.StatusOK || rec.Body.String() != "198.51.100.7" {
		t.Fatalf("untrusted proxy XFF must be ignored: %d %q", rec.Code, rec.Body.String())
	}
	rec = do("198.51.100.7:1111", "203.0.113.10")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("untrusted source should be limited by remote addr: %d %q", rec.Code, rec.Body.String())
	}
}
