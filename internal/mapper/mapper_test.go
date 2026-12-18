package mapper

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/great-magician-01/any-blog/internal/entity"
)

func TestUserJSONOmitsPasswordHash(t *testing.T) {
	raw, err := json.Marshal(User(&entity.User{ID: 1, Username: "admin", DisplayName: "随记", PasswordHash: "secret-hash"}))
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if len(body) != 3 || body["id"] != float64(1) || body["username"] != "admin" || body["display_name"] != "随记" {
		t.Fatalf("user json = %s", raw)
	}
	if strings.Contains(string(raw), "secret-hash") || strings.Contains(string(raw), "password") {
		t.Fatalf("user json leaked password hash: %s", raw)
	}
}

func TestPostJSONMatchesContract(t *testing.T) {
	published := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	post := &entity.Post{
		PostSummary: entity.PostSummary{
			ID: 5, Slug: "hello", Title: "标题", Summary: "摘要", CoverURL: "/uploads/a.jpg",
			Status: entity.StatusPublished, ReadingMinutes: 3, PublishedAt: &published, UpdatedAt: published,
			Category: &entity.Category{ID: 1, Slug: "life", Name: "生活随笔", Color: "#94855f", Count: 2},
		},
		ContentMD: "# 标题", ContentHTML: "<h1>标题</h1>", DisplayFormat: entity.FormatMD,
		RenderedHTML: "<h1>标题</h1>", Tags: []entity.Tag{{ID: 9, Slug: "go", Name: "Go"}},
	}
	raw, err := json.Marshal(Post(post))
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		"id", "slug", "title", "summary", "cover_url", "status", "reading_minutes",
		"published_at", "updated_at", "category", "content_md", "content_html",
		"display_format", "rendered_html", "tags",
	} {
		if _, ok := body[key]; !ok {
			t.Errorf("post json missing key %q: %s", key, raw)
		}
	}
	tags, _ := body["tags"].([]any)
	if len(tags) != 1 {
		t.Fatalf("tags = %v", body["tags"])
	}
	tag, _ := tags[0].(map[string]any)
	if tag["id"] != float64(9) || tag["slug"] != "go" || tag["name"] != "Go" || tag["count"] != float64(0) {
		t.Fatalf("tag json = %v", tag)
	}

	post.Category = nil
	post.Tags = nil
	raw, _ = json.Marshal(Post(post))
	body = nil
	_ = json.Unmarshal(raw, &body)
	if _, ok := body["category"]; ok {
		t.Fatalf("nil category should be omitted: %s", raw)
	}
	if tags, ok := body["tags"].([]any); !ok || len(tags) != 0 {
		t.Fatalf("nil tags should encode as []: %s", raw)
	}
}

func TestPostListAndUploadJSON(t *testing.T) {
	listRaw, _ := json.Marshal(PostList(&entity.ListResult{}))
	if string(listRaw) != `{"items":[],"next_cursor":"","total":0}` {
		t.Fatalf("empty list json = %s", listRaw)
	}
	raw, _ := json.Marshal(Upload(&entity.Upload{URL: "/uploads/a.png", Mime: "image/png", Kind: entity.KindImage, Name: "a.png", Size: 12}))
	if string(raw) != `{"url":"/uploads/a.png","mime":"image/png","kind":"image","name":"a.png","size":12}` {
		t.Fatalf("upload json = %s", raw)
	}
}
