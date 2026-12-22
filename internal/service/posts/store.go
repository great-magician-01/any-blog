package posts

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/great-magician-01/any-blog/internal/content"
	"github.com/great-magician-01/any-blog/internal/entity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store 使用手写 pgx SQL 实现 PostStore。
type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

const summaryColumns = "p.id, p.slug, p.title, p.summary, p.cover_url, p.status, p.reading_minutes, p.published_at, p.updated_at, c.id, c.slug, c.name, c.color"

const fullColumns = summaryColumns + ", p.content_md, p.content_html, p.display_format"

// List 固定多取一条（limit+1）交给 service 判断是否还有下一页。
func (s *Store) List(ctx context.Context, params entity.ListParams) ([]entity.PostSummary, int, error) {
	where, args := buildFilters(params)
	countSQL := "SELECT count(*) FROM posts p LEFT JOIN categories c ON c.id = p.category_id WHERE " + strings.Join(where, " AND ")
	var total int
	if err := s.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	order := listOrderClause(params.Status)
	if clause := appendCursorFilter(params, &args); clause != "" {
		where = append(where, clause)
	}
	args = append(args, params.Limit+1)

	query := "SELECT " + summaryColumns + " FROM posts p LEFT JOIN categories c ON c.id = p.category_id WHERE " +
		strings.Join(where, " AND ") + " ORDER BY " + order + " LIMIT $" + strconv.Itoa(len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.PostSummary, 0, params.Limit)
	for rows.Next() {
		item, err := scanSummary(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *Store) GetBySlug(ctx context.Context, slug string) (*entity.Post, error) {
	row := s.pool.QueryRow(ctx, "SELECT "+fullColumns+" FROM posts p LEFT JOIN categories c ON c.id = p.category_id WHERE p.slug = $1", slug)
	post, err := scanPost(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	return s.withTags(ctx, post)
}

func (s *Store) GetByID(ctx context.Context, id int64) (*entity.Post, error) {
	row := s.pool.QueryRow(ctx, "SELECT "+fullColumns+" FROM posts p LEFT JOIN categories c ON c.id = p.category_id WHERE p.id = $1", id)
	post, err := scanPost(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	return s.withTags(ctx, post)
}

func (s *Store) withTags(ctx context.Context, post *entity.Post) (*entity.Post, error) {
	tags, err := s.tagsOf(ctx, post.ID)
	if err != nil {
		return nil, err
	}
	post.Tags = tags
	return post, nil
}

func (s *Store) Create(ctx context.Context, slug string, in entity.PostInput) (int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var publishedAt *time.Time
	if in.Status == entity.StatusPublished {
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
		return 0, err
	}
	if err := setTags(ctx, tx, id, in.Tags); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Store) Update(ctx context.Context, id int64, in entity.PostInput) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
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
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	if _, err := tx.Exec(ctx, "DELETE FROM post_tags WHERE post_id = $1", id); err != nil {
		return err
	}
	if err := setTags(ctx, tx, id, in.Tags); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM posts WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func (s *Store) Categories(ctx context.Context) ([]entity.Category, error) {
	rows, err := s.pool.Query(ctx,
		"SELECT c.id, c.slug, c.name, c.color, count(p.id) FILTER (WHERE p.status = 'published') AS cnt "+
			"FROM categories c LEFT JOIN posts p ON p.category_id = c.id "+
			"GROUP BY c.id ORDER BY c.sort, c.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entity.Category, 0, 8)
	for rows.Next() {
		var c entity.Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.Color, &c.Count); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (s *Store) Tags(ctx context.Context) ([]entity.Tag, error) {
	rows, err := s.pool.Query(ctx,
		"SELECT t.id, t.slug, t.name, count(p.id) AS cnt FROM tags t "+
			"JOIN post_tags pt ON pt.tag_id = t.id "+
			"JOIN posts p ON p.id = pt.post_id AND p.status = 'published' "+
			"GROUP BY t.id ORDER BY cnt DESC, t.name LIMIT 200")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entity.Tag, 0, 32)
	for rows.Next() {
		var t entity.Tag
		if err := rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Count); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func (s *Store) tagsOf(ctx context.Context, postID int64) ([]entity.Tag, error) {
	rows, err := s.pool.Query(ctx,
		"SELECT t.id, t.slug, t.name FROM tags t JOIN post_tags pt ON pt.tag_id = t.id "+
			"WHERE pt.post_id = $1 ORDER BY t.name", postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entity.Tag, 0, 8)
	for rows.Next() {
		var t entity.Tag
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

// listOrderClause 草稿按更新时间倒序、已发布按发布时间倒序，均带 id 保证分页顺序稳定。
func listOrderClause(status string) string {
	if status == entity.StatusDraft {
		return "p.updated_at DESC, p.id DESC"
	}
	return "p.published_at DESC, p.id DESC"
}

// appendCursorFilter 把游标参数追加到 args 末尾并返回对应的位置条件（占位符编号与追加后的参数位置一致）。
func appendCursorFilter(params entity.ListParams, args *[]any) string {
	if params.Before == nil {
		return ""
	}
	col := "p.published_at"
	if params.Status == entity.StatusDraft {
		col = "p.updated_at"
	}
	*args = append(*args, params.Before.Time, params.Before.ID)
	return fmt.Sprintf("(%s, p.id) < ($%d, $%d)", col, len(*args)-1, len(*args))
}

func buildFilters(params entity.ListParams) ([]string, []any) {
	where := make([]string, 0, 4)
	args := make([]any, 0, 4)

	if params.Status == entity.StatusDraft {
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

func scanSummary(row pgx.Row) (*entity.PostSummary, error) {
	var s entity.PostSummary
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
		s.Category = &entity.Category{ID: catID.Int64, Slug: catSlug.String, Name: catName.String, Color: catColor.String}
	}
	return &s, nil
}

func scanPost(row pgx.Row) (*entity.Post, error) {
	var p entity.Post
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
		p.Category = &entity.Category{ID: catID.Int64, Slug: catSlug.String, Name: catName.String, Color: catColor.String}
	}
	return &p, nil
}
