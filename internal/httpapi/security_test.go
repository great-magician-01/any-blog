package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/config"
)

func TestSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, secure := range []bool{true, false} {
		r := gin.New()
		r.Use(securityHeaders(&config.Config{CookieSecure: secure}))
		r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		h := rec.Header()
		if h.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("secure=%v: missing nosniff", secure)
		}
		if h.Get("X-Frame-Options") != "DENY" {
			t.Errorf("secure=%v: X-Frame-Options = %q", secure, h.Get("X-Frame-Options"))
		}
		csp := h.Get("Content-Security-Policy")
		if !strings.Contains(csp, "frame-ancestors 'none'") || !strings.Contains(csp, "script-src 'self'") {
			t.Errorf("secure=%v: CSP = %q", secure, csp)
		}
		if h.Get("Referrer-Policy") != "strict-origin-when-cross-origin" {
			t.Errorf("secure=%v: Referrer-Policy = %q", secure, h.Get("Referrer-Policy"))
		}
		if h.Get("Permissions-Policy") == "" {
			t.Errorf("secure=%v: missing Permissions-Policy", secure)
		}
		hsts := h.Get("Strict-Transport-Security")
		if secure && hsts == "" {
			t.Error("secure cookie mode should send HSTS")
		}
		if !secure && hsts != "" {
			t.Errorf("insecure mode should not send HSTS: %q", hsts)
		}
	}
}

func TestOriginCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(originCheck([]string{"https://blog.example.com"}))
	r.Any("/x", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	cases := []struct {
		name    string
		method  string
		host    string
		origin  string
		referer string
		want    int
	}{
		{name: "same origin post", method: http.MethodPost, host: "notes.example.com", origin: "https://notes.example.com", want: http.StatusNoContent},
		{name: "same origin default port", method: http.MethodPatch, host: "notes.example.com", origin: "https://notes.example.com:443", want: http.StatusNoContent},
		{name: "cross origin post", method: http.MethodPost, host: "notes.example.com", origin: "https://evil.example", want: http.StatusForbidden},
		{name: "cross origin referer", method: http.MethodDelete, host: "notes.example.com", referer: "https://evil.example/page", want: http.StatusForbidden},
		{name: "null origin", method: http.MethodPost, host: "notes.example.com", origin: "null", want: http.StatusForbidden},
		{name: "no browser origin", method: http.MethodPost, host: "notes.example.com", want: http.StatusNoContent},
		{name: "configured allowed origin", method: http.MethodPost, host: "internal:16890", origin: "https://blog.example.com", want: http.StatusNoContent},
		{name: "cross origin get allowed", method: http.MethodGet, host: "notes.example.com", origin: "https://evil.example", want: http.StatusNoContent},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "http://"+tc.host+"/x", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.referer != "" {
				req.Header.Set("Referer", tc.referer)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestBodyLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/x", bodyLimit(16), func(c *gin.Context) {
		var in map[string]string
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad"})
			return
		}
		c.Status(http.StatusNoContent)
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{"a":"01234567890123456789"}`)))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized status = %d, body = %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{"a":"b"}`)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("small body status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestRateLimiterWindow(t *testing.T) {
	now := time.Unix(1000, 0)
	l := newRateLimiter(2, time.Minute)
	l.now = func() time.Time { return now }
	if !l.allow("a") || !l.allow("a") {
		t.Fatal("first two requests should pass")
	}
	if l.allow("a") {
		t.Fatal("third request in window should be limited")
	}
	if !l.allow("b") {
		t.Fatal("other key should have its own budget")
	}
	now = now.Add(time.Minute)
	if !l.allow("a") {
		t.Fatal("new window should allow again")
	}
}

func TestCombinedRateLimitUsesTrustedProxyClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := r.SetTrustedProxies([]string{"10.0.0.1"}); err != nil {
		t.Fatalf("SetTrustedProxies: %v", err)
	}
	perIP := newRateLimiter(1, time.Minute)
	global := newRateLimiter(100, time.Minute)
	r.POST("/login", combinedRateLimit(perIP, global), func(c *gin.Context) {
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

func TestStaticServingNoDirectoryListing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dist := t.TempDir()
	assets := filepath.Join(dist, "assets", "sub")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte("<html>index</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assets, "nested.js"), []byte("nested"), 0o644); err != nil {
		t.Fatal(err)
	}

	r := gin.New()
	r.Use(securityHeaders(&config.Config{}))
	registerStatic(r, dist)

	serve := func(target string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	rec := serve("/assets/app.js")
	if rec.Code != http.StatusOK || rec.Body.String() != "console.log(1)" {
		t.Fatalf("asset: %d %q", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("asset cache header = %q", rec.Header().Get("Cache-Control"))
	}
	for _, target := range []string{"/assets/", "/assets/sub/", "/assets/missing.js", "/assets/%2e%2e/index.html"} {
		rec := serve(target)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s status = %d, want 404 (body=%q)", target, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "console.log") || strings.Contains(rec.Body.String(), "index") {
			t.Errorf("%s leaked file content: %q", target, rec.Body.String())
		}
	}
	rec = serve("/posts/hello")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "index") {
		t.Fatalf("spa fallback: %d %q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("spa fallback cache header = %q", rec.Header().Get("Cache-Control"))
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("spa fallback should include CSP")
	}
}
