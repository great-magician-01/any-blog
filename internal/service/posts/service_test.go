package posts

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/great-magician-01/any-blog/internal/entity"
)

type fakePostStore struct {
	PostStore
	lastParams entity.ListParams
	items      []entity.PostSummary
	total      int
	post       *entity.Post
}

func (f *fakePostStore) List(_ context.Context, params entity.ListParams) ([]entity.PostSummary, int, error) {
	f.lastParams = params
	return f.items, f.total, nil
}

func (f *fakePostStore) GetBySlug(context.Context, string) (*entity.Post, error) {
	return f.post, nil
}

func TestNormalizePostInput(t *testing.T) {
	t.Run("title required", func(t *testing.T) {
		in := entity.PostInput{Title: "   "}
		err := normalize(&in)
		var apiErr *entity.APIError
		if !errors.As(err, &apiErr) || apiErr.Status != 400 || apiErr.Message != "标题不能为空" {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("publish requires matching body", func(t *testing.T) {
		in := entity.PostInput{Title: "标题", Status: entity.StatusPublished, DisplayFormat: entity.FormatMD, ContentHTML: "<p>body</p>"}
		if err := normalize(&in); err == nil || !strings.Contains(err.Error(), "发布前需要填写正文") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("derive fields from display format", func(t *testing.T) {
		in := entity.PostInput{
			Title:         " 标题 ",
			Status:        entity.StatusPublished,
			DisplayFormat: entity.FormatMD,
			ContentMD:     "# 标题\n\n![封面](/uploads/2026/12/a.jpg)\n\n第一段正文内容。\n",
			Tags:          []string{"Go"},
		}
		if err := normalize(&in); err != nil {
			t.Fatalf("normalize: %v", err)
		}
		if in.Title != "标题" || in.Status != entity.StatusPublished {
			t.Fatalf("normalized = %+v", in)
		}
		if in.CoverURL != "/uploads/2026/12/a.jpg" {
			t.Fatalf("cover = %q", in.CoverURL)
		}
		if in.ReadingMinutes != 1 {
			t.Fatalf("reading minutes = %d", in.ReadingMinutes)
		}
		if in.Summary == "" || strings.Contains(in.Summary, "#") {
			t.Fatalf("summary = %q", in.Summary)
		}
	})
	t.Run("defaults draft and html format, sanitizes html", func(t *testing.T) {
		in := entity.PostInput{Title: "标题", ContentHTML: `<p>正文</p><script>alert(1)</script>`}
		if err := normalize(&in); err != nil {
			t.Fatalf("normalize: %v", err)
		}
		if in.Status != entity.StatusDraft || in.DisplayFormat != entity.FormatHTML {
			t.Fatalf("defaults = %s/%s", in.Status, in.DisplayFormat)
		}
		if strings.Contains(in.ContentHTML, "<script") {
			t.Fatalf("html not sanitized: %s", in.ContentHTML)
		}
	})
}

func TestListNormalizesParamsAndPaginates(t *testing.T) {
	ts := entity.PostSummary{ID: 3, PublishedAt: ptrTime()}
	ts2 := entity.PostSummary{ID: 2, PublishedAt: ptrTime()}
	ts3 := entity.PostSummary{ID: 1, PublishedAt: ptrTime()}
	store := &fakePostStore{items: []entity.PostSummary{ts, ts2, ts3}, total: 9}
	svc := New(store)

	result, err := svc.List(context.Background(), entity.ListParams{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if store.lastParams.Status != entity.StatusPublished || store.lastParams.Limit != 6 {
		t.Fatalf("normalized params = %+v", store.lastParams)
	}
	if len(result.Items) != 3 || result.NextCursor != "" || result.Total != 9 {
		t.Fatalf("result = %+v", result)
	}

	store.items = []entity.PostSummary{ts, ts2, ts3}
	result, err = svc.List(context.Background(), entity.ListParams{Status: entity.StatusPublished, Limit: 2})
	if err != nil {
		t.Fatalf("list page: %v", err)
	}
	if len(result.Items) != 2 || result.NextCursor == "" {
		t.Fatalf("page result = %+v", result)
	}
	decodedAt, decodedID, err := decodeCursor(result.NextCursor)
	if err != nil || decodedID != 2 || !decodedAt.Equal(*ts2.PublishedAt) {
		t.Fatalf("cursor = %q (%v, %d, %v)", result.NextCursor, decodedAt, decodedID, err)
	}

	store.items = nil
	result, err = svc.List(context.Background(), entity.ListParams{Status: entity.StatusDraft})
	if err != nil {
		t.Fatalf("draft list: %v", err)
	}
	if store.lastParams.Status != entity.StatusDraft || result.Items == nil || len(result.Items) != 0 {
		t.Fatalf("draft list result = %+v", result)
	}
}

func TestListRejectsInvalidCursor(t *testing.T) {
	svc := New(&fakePostStore{})
	_, err := svc.List(context.Background(), entity.ListParams{Status: entity.StatusPublished, Cursor: "!!!"})
	var apiErr *entity.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 400 || apiErr.Message != "无效的分页游标" {
		t.Fatalf("err = %v", err)
	}
}

func TestGetBySlugRendersContent(t *testing.T) {
	store := &fakePostStore{post: &entity.Post{
		PostSummary:   entity.PostSummary{ID: 1, Slug: "hello"},
		ContentMD:     "# 你好",
		DisplayFormat: entity.FormatMD,
	}}
	post, err := New(store).GetBySlug(context.Background(), "hello")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !strings.Contains(post.RenderedHTML, "<h1") {
		t.Fatalf("rendered = %q", post.RenderedHTML)
	}
}

func ptrTime() *time.Time {
	t := time.Unix(1700000000, 0)
	return &t
}
