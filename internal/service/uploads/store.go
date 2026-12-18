package uploads

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Store 使用手写 pgx SQL 实现 UploadStore。
type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) CreateUpload(ctx context.Context, path, mime string, size int64) error {
	_, err := s.pool.Exec(ctx, "INSERT INTO uploads (path, mime, size) VALUES ($1, $2, $3)", path, mime, size)
	return err
}

func (s *Store) OldUploads(ctx context.Context, before time.Time, limit int) ([]string, error) {
	rows, err := s.pool.Query(ctx, "SELECT path FROM uploads WHERE created_at < $1 ORDER BY id LIMIT $2", before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var paths []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		paths = append(paths, p)
	}
	return paths, rows.Err()
}

func (s *Store) IsReferenced(ctx context.Context, path string) (bool, error) {
	var referenced bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM posts
			WHERE content_md LIKE '%' || $1 || '%'
			   OR content_html LIKE '%' || $1 || '%'
			   OR cover_url = $1
		)`, path,
	).Scan(&referenced)
	return referenced, err
}

func (s *Store) DeleteUpload(ctx context.Context, path string) (bool, error) {
	tag, err := s.pool.Exec(ctx, "DELETE FROM uploads WHERE path = $1", path)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
