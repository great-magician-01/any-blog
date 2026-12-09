package posts

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/great-magician-01/any-blog/internal/content"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("post not found")

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

const summaryColumns = "p.id, p.slug, p.title, p.summary, p.cover_url, p.status, p.reading_minutes, p.published_at, p.updated_at, c.id, c.slug, c.name, c.color"

const fullColumns = summaryColumns + ", p.content_md, p.content_html, p.display_format"

func (r *Repo) List(ctx context.Context, params ListParams) (*ListResult, error) {
	where, args := buildFilters(params)
	countSQL := "SELECT count(*) FROM posts p LEFT JOIN categories c ON c.id = p.category_id WHERE " + strings.Join(where, " AND ")
	var total int
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, err
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 6
	}
	if limit > 50 {
		limit = 50
	}

	order := "p.published_at DESC, p.id DESC"
	if params.Status == "draft" {
		order = "p.updated_at DESC"
	}

	if params.Status != "draft" && params.Cursor != "" {
		ts, id, err := decodeCursor(params.Cursor)
		if err != nil {
			return nil, fmt.Errorf("无效的分页游标")
		}
		args = append(args, ts, id)
		where = append(where, fmt.Sprintf("(p.published_at, p.id) < ($%d, $%d)", len(args)-1, len(args)))
	}
	args = append(args, limit+1)

	query := "SELECT " + summaryColumns + " FROM posts p LEFT JOIN categories c ON c.id = p.category_id WHERE " +
		strings.Join(where, " AND ") + " ORDER BY " + order + " LIMIT $" + strconv.Itoa(len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]PostSummary, 0, limit)
	for rows.Next() {
		item, err := scanSummary(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	next := ""
	if len(items) > limit {
		items = items[:limit]
		last := items[len(items)-1]
		if last.PublishedAt != nil {
			next = encodeCursor(*last.PublishedAt, last.ID)
		}
	}

	return &ListResult{Items: items, NextCursor: next, Total: total}, nil
}

func (r *Repo) GetBySlug(ctx context.Context, slug string) (*Post, error) {
	row := r.pool.QueryRow(ctx, "SELECT "+fullColumns+" FROM posts p LEFT JOIN categories c ON c.id = p.category_id WHERE p.slug = $1", slug)
	post, err := scanPost(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return r.finishPost(ctx, post)
}

func (r *Repo) GetByID(ctx context.Context, id int64) (*Post, error) {
	row := r.pool.QueryRow(ctx, "SELECT "+fullColumns+" FROM posts p LEFT JOIN categories c ON c.id = p.category_id WHERE p.id = $1", id)
	post, err := scanPost(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return r.finishPost(ctx, post)
}

func (r *Repo) finishPost(ctx context.Context, post *Post) (*Post, error) {
	tags, err := r.tagsOf(ctx, post.ID)
	if err != nil {
		return nil, err
	}
	post.Tags = tags
	if post.DisplayFormat == "md" {
		post.RenderedHTML = content.RenderMarkdown(post.ContentMD)
	} else {
		post.RenderedHTML = content.SanitizeHTML(post.ContentHTML)
	}
	return post, nil
}

func (r *Repo) Create(ctx context.Context, in PostInput) (*Post, error) {
	slug := content.NewPostSlug(in.Title)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var publishedAt *time.Time
	if in.Status == "published" {
		now := time.Now()
		publishedAt = &now
	}

	var id int64
	err = tx.QueryRow(ctx,
		"INSERT INTO posts (slug, title, content_md, content_html, display_format, category_id, summary, cover_url, status, reading_minutes, published_at) "+
			"VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id",
		slug, in.Title, in.ContentMD, in.ContentHTML, in.DisplayFormat, in.CategoryID,
		in.Summary, in.CoverURL, in.Status, in.ReadingMinutes, publishedAt,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	if err := setTags(ctx, tx, id, in.Tags); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetBySlug(ctx, slug)
}

func (r *Repo) Update(ctx context.Context, id int64, in PostInput) (*Post, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx,
		"UPDATE posts SET title = $2, content_md = $3, content_html = $4, display_format = $5, "+
			"category_id = $6, summary = $7, cover_url = $8, status = $9, reading_minutes = $10, "+
			"published_at = CASE WHEN $9 = 'published' THEN COALESCE(published_at, now()) ELSE NULL END, "+
			"updated_at = now() WHERE id = $1",
		id, in.Title, in.ContentMD, in.ContentHTML, in.DisplayFormat, in.CategoryID,
		in.Summary, in.CoverURL, in.Status, in.ReadingMinutes,
	)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	if _, err := tx.Exec(ctx, "DELETE FROM post_tags WHERE post_id = $1", id); err != nil {
		return nil, err
	}
	if err := setTags(ctx, tx, id, in.Tags); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM posts WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) Categories(ctx context.Context) ([]Category, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT c.id, c.slug, c.name, c.color, count(p.id) FILTER (WHERE p.status = 'published') AS cnt "+
			"FROM categories c LEFT JOIN posts p ON p.category_id = c.id "+
			"GROUP BY c.id ORDER BY c.sort, c.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Category, 0, 8)
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.Color, &c.Count); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *Repo) Tags(ctx context.Context) ([]Tag, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT t.id, t.slug, t.name, count(p.id) AS cnt FROM tags t "+
			"JOIN post_tags pt ON pt.tag_id = t.id "+
			"JOIN posts p ON p.id = pt.post_id AND p.status = 'published' "+
			"GROUP BY t.id ORDER BY cnt DESC, t.name LIMIT 200")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Tag, 0, 32)
	for rows.Next() {
		var t Tag
		if err := rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Count); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func (r *Repo) tagsOf(ctx context.Context, postID int64) ([]Tag, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT t.id, t.slug, t.name FROM tags t JOIN post_tags pt ON pt.tag_id = t.id "+
			"WHERE pt.post_id = $1 ORDER BY t.name", postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Tag, 0, 8)
	for rows.Next() {
		var t Tag
		if err := rows.Scan(&t.ID, &t.Slug, &t.Name); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func setTags(ctx context.Context, tx pgx.Tx, postID int64, names []string) error {
	seen := make(map[string]bool, len(names))
	for _, raw := range names {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		slug := content.TagSlug(name)
		if seen[slug] {
			continue
		}
		seen[slug] = true

		var tagID int64
		if err := tx.QueryRow(ctx,
			"INSERT INTO tags (slug, name) VALUES ($1, $2) ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name RETURNING id",
			slug, name,
		).Scan(&tagID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO post_tags (post_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", postID, tagID); err != nil {
			return err
		}
	}
	return nil
}

func buildFilters(params ListParams) ([]string, []any) {
	where := make([]string, 0, 4)
	args := make([]any, 0, 4)

	if params.Status == "draft" {
		where = append(where, "p.status = 'draft'")
	} else {
		where = append(where, "p.status = 'published'")
	}
	if params.Category != "" {
		args = append(args, params.Category)
		where = append(where, fmt.Sprintf("c.slug = $%d", len(args)))
	}
	if params.Tag != "" {
		args = append(args, params.Tag)
		where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM post_tags pt JOIN tags t ON t.id = pt.tag_id WHERE pt.post_id = p.id AND t.slug = $%d)", len(args)))
	}
	if q := strings.TrimSpace(params.Query); q != "" {
		args = append(args, "%"+q+"%")
		where = append(where, fmt.Sprintf("(p.title ILIKE $%d OR p.summary ILIKE $%d)", len(args), len(args)))
	}
	return where, args
}

func scanSummary(row pgx.Row) (*PostSummary, error) {
	var s PostSummary
	var published pgtype.Timestamptz
	var catID pgtype.Int8
	var catSlug, catName, catColor pgtype.Text

	if err := row.Scan(&s.ID, &s.Slug, &s.Title, &s.Summary, &s.CoverURL, &s.Status,
		&s.ReadingMinutes, &published, &s.UpdatedAt, &catID, &catSlug, &catName, &catColor); err != nil {
		return nil, err
	}
	if published.Valid {
		t := published.Time
		s.PublishedAt = &t
	}
	if catID.Valid {
		s.Category = &Category{ID: catID.Int64, Slug: catSlug.String, Name: catName.String, Color: catColor.String}
	}
	return &s, nil
}

func scanPost(row pgx.Row) (*Post, error) {
	var p Post
	var published pgtype.Timestamptz
	var catID pgtype.Int8
	var catSlug, catName, catColor pgtype.Text

	if err := row.Scan(&p.ID, &p.Slug, &p.Title, &p.Summary, &p.CoverURL, &p.Status,
		&p.ReadingMinutes, &published, &p.UpdatedAt, &catID, &catSlug, &catName, &catColor,
		&p.ContentMD, &p.ContentHTML, &p.DisplayFormat); err != nil {
		return nil, err
	}
	if published.Valid {
		t := published.Time
		p.PublishedAt = &t
	}
	if catID.Valid {
		p.Category = &Category{ID: catID.Int64, Slug: catSlug.String, Name: catName.String, Color: catColor.String}
	}
	return &p, nil
}

func encodeCursor(t time.Time, id int64) string {
	raw := t.Format(time.RFC3339Nano) + "|" + strconv.FormatInt(id, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(s string) (time.Time, int64, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, 0, err
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, 0, fmt.Errorf("bad cursor")
	}
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, 0, err
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return time.Time{}, 0, err
	}
	return t, id, nil
}
