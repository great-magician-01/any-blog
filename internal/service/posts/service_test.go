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

func TestListDraftCursorPagination(t *testing.T) {
	t1 := time.Date(2026, 12, 20, 12, 0, 1, 123456000, time.UTC)
	t0 := t1.Add(-time.Minute)
	// 前两条草稿 updated_at 相同，验证游标带 id 决胜翻页
	items := []entity.PostSummary{
		{ID: 3, Status: entity.StatusDraft, PublishedAt: nil, UpdatedAt: t1},
		{ID: 2, Status: entity.StatusDraft, PublishedAt: nil, UpdatedAt: t1},
		{ID: 1, Status: entity.StatusDraft, PublishedAt: nil, UpdatedAt: t0},
	}
	store := &fakePostStore{items: items, total: 55}
	svc := New(store)

	result, err := svc.List(context.Background(), entity.ListParams{Status: entity.StatusDraft, Limit: 2})
	if err != nil {
		t.Fatalf("draft page: %v", err)
	}
	if len(result.Items) != 2 || result.Total != 55 || result.NextCursor == "" {
		t.Fatalf("draft page result = %+v", result)
	}
	ts, id, err := decodeCursor(result.NextCursor)
	if err != nil || id != 2 || !ts.Equal(t1) {
		t.Fatalf("draft cursor decoded = %v, %d, %v", ts, id, err)
	}

	store.items = items[2:]
	nextPage, err := svc.List(context.Background(), entity.ListParams{Status: entity.StatusDraft, Limit: 2, Cursor: result.NextCursor})
	if err != nil {
		t.Fatalf("draft next page: %v", err)
	}
	if store.lastParams.Before == nil || store.lastParams.Before.ID != 2 || !store.lastParams.Before.Time.Equal(t1) {
		t.Fatalf("draft Before = %+v", store.lastParams.Before)
	}
	if len(nextPage.Items) != 1 || nextPage.NextCursor != "" || nextPage.Total != 55 {
		t.Fatalf("draft next page result = %+v", nextPage)
	}

	_, err = svc.List(context.Background(), entity.ListParams{Status: entity.StatusDraft, Cursor: "!!!"})
	var apiErr *entity.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 400 || apiErr.Message != "无效的分页游标" {
		t.Fatalf("invalid draft cursor err = %v", err)
	}
}

func TestEncodeCursorTruncatesToMicrosecond(t *testing.T) {
	in := time.Date(2026, 12, 20, 12, 0, 0, 123456789, time.FixedZone("CST", 8*3600))
	got, id, err := decodeCursor(encodeCursor(in, 42))
	if err != nil || id != 42 {
		t.Fatalf("decode err=%v id=%d", err, id)
	}
	if got.Nanosecond() != 123456000 || !got.Equal(in.Truncate(time.Microsecond)) {
		t.Fatalf("got time = %v, want %v", got, in.Truncate(time.Microsecond))
	}
}

func TestListCursorSQLClauses(t *testing.T) {
	t1 := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	if got := listOrderClause(entity.StatusDraft); got != "p.updated_at DESC, p.id DESC" {
		t.Fatalf("draft order = %q", got)
	}
	if got := listOrderClause(entity.StatusPublished); got != "p.published_at DESC, p.id DESC" {
		t.Fatalf("published order = %q", got)
	}

	// 带关键词过滤时 args 已有 1 个参数，游标两个参数应占 $2、$3
	base := entity.ListParams{Status: entity.StatusDraft, Query: "词"}
	_, baseArgs := buildFilters(base)
	draftParams := base
	draftParams.Before = &entity.PostCursor{Time: t1, ID: 42}
	args := append([]any(nil), baseArgs...)
	clause := appendCursorFilter(draftParams, &args)
	if clause != "(p.updated_at, p.id) < ($2, $3)" || len(args) != 3 || args[1] != t1 || args[2] != int64(42) {
		t.Fatalf("draft clause=%q args=%v", clause, args)
	}

	noBeforeArgs := []any{}
	if got := appendCursorFilter(base, &noBeforeArgs); got != "" || len(noBeforeArgs) != 0 {
		t.Fatalf("nil Before should add nothing: %q %v", got, noBeforeArgs)
	}

	pubParams := entity.ListParams{Status: entity.StatusPublished, Before: &entity.PostCursor{Time: t1, ID: 9}}
	pubArgs := []any{}
	pubClause := appendCursorFilter(pubParams, &pubArgs)
	if pubClause != "(p.published_at, p.id) < ($1, $2)" || len(pubArgs) != 2 {
		t.Fatalf("published clause=%q args=%v", pubClause, pubArgs)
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
