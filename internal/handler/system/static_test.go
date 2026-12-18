package system

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/config"
	"github.com/great-magician-01/any-blog/internal/middleware"
)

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
	r.Use(middleware.SecurityHeaders(&config.Config{}))
	RegisterStatic(r, dist)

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
