package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/config"
)

func TestSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, secure := range []bool{true, false} {
		r := gin.New()
		r.Use(SecurityHeaders(&config.Config{CookieSecure: secure}))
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
	r.Use(OriginCheck([]string{"https://blog.example.com"}))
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
		{name: "same origin default port", method: http.MethodPost, host: "notes.example.com", origin: "https://notes.example.com:443", want: http.StatusNoContent},
		{name: "cross origin post", method: http.MethodPost, host: "notes.example.com", origin: "https://evil.example", want: http.StatusForbidden},
		{name: "cross origin referer", method: http.MethodPost, host: "notes.example.com", referer: "https://evil.example/page", want: http.StatusForbidden},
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
	r.POST("/x", BodyLimit(16), func(c *gin.Context) {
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
