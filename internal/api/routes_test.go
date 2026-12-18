package api

import (
	"net/http"
	"testing"

	"github.com/great-magician-01/any-blog/internal/config"
	authservice "github.com/great-magician-01/any-blog/internal/service/auth"
	postservice "github.com/great-magician-01/any-blog/internal/service/posts"
	uploadservice "github.com/great-magician-01/any-blog/internal/service/uploads"
)

func TestRoutesUseOnlyGetAndPost(t *testing.T) {
	uploads, err := uploadservice.New(nil, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("new upload service: %v", err)
	}
	srv, err := New(Deps{
		Config:  &config.Config{StaticDir: t.TempDir()},
		Auth:    authservice.New(nil, 7),
		Posts:   postservice.New(nil),
		Uploads: uploads,
	})
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

	got := make(map[string]bool)
	for _, route := range srv.engine.Routes() {
		got[route.Method+" "+route.Path] = true
		if route.Method != http.MethodGet && route.Method != http.MethodPost {
			t.Errorf("route %s %s uses unsupported method %s", route.Method, route.Path, route.Method)
		}
	}

	want := []string{
		"GET /api/health",
		"POST /api/auth/login",
		"GET /api/auth/me",
		"POST /api/auth/me",
		"POST /api/auth/password",
		"POST /api/auth/logout",
		"GET /api/posts",
		"POST /api/posts",
		"GET /api/posts/:slug",
		"POST /api/posts/:id",
		"POST /api/posts/:id/delete",
		"GET /api/categories",
		"GET /api/tags",
		"POST /api/preview",
		"POST /api/uploads",
		"GET /uploads/*filepath",
	}
	for _, route := range want {
		if !got[route] {
			t.Errorf("missing expected route %s", route)
		}
	}
}
