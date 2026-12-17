package uploads

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var uploadURLPattern = regexp.MustCompile(`/uploads/\d{4}/\d{2}/[0-9a-f]+\.[a-z0-9]+`)

// ReferencedUploadPaths 从文本中提取本站上传附件的 URL。
func ReferencedUploadPaths(texts ...string) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, text := range texts {
		for _, match := range uploadURLPattern.FindAllString(text, -1) {
			if _, ok := seen[match]; ok {
				continue
			}
			seen[match] = struct{}{}
			out = append(out, match)
		}
	}
	return out
}

// CleanupOrphans 清理 created_at 早于 minAge、且已不被任何文章引用的上传记录与本地文件。
// 只处理上传满 minAge 的文件，避免删掉刚上传但尚未保存进文章的附件。
func CleanupOrphans(ctx context.Context, pool *pgxpool.Pool, uploadDir string, minAge time.Duration) (int, error) {
	cutoff := time.Now().Add(-minAge)
	rows, err := pool.Query(ctx, `SELECT path FROM uploads WHERE created_at < $1 ORDER BY id LIMIT 500`, cutoff)
	if err != nil {
		return 0, err
	}
	var paths []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return 0, err
		}
		paths = append(paths, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	base, err := filepath.Abs(uploadDir)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, p := range paths {
		var referenced bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS (
				SELECT 1 FROM posts
				WHERE content_md LIKE '%' || $1 || '%'
				   OR content_html LIKE '%' || $1 || '%'
				   OR cover_url = $1
			)`, p,
		).Scan(&referenced); err != nil {
			return removed, err
		}
		if referenced {
			continue
		}
		tag, err := pool.Exec(ctx, `DELETE FROM uploads WHERE path = $1`, p)
		if err != nil {
			return removed, err
		}
		if tag.RowsAffected() == 0 {
			continue
		}
		rel := strings.TrimPrefix(p, "/uploads/")
		full, err := filepath.Abs(filepath.Join(base, filepath.FromSlash(rel)))
		if err == nil && strings.HasPrefix(full, base+string(os.PathSeparator)) {
			_ = os.Remove(full)
		}
		removed++
	}
	return removed, nil
}
