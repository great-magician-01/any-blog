package uploads

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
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
func (s *Service) CleanupOrphans(ctx context.Context, minAge time.Duration) (int, error) {
	paths, err := s.store.OldUploads(ctx, time.Now().Add(-minAge), 500)
	if err != nil {
		return 0, err
	}
	base, err := filepath.Abs(s.dir)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, p := range paths {
		referenced, err := s.store.IsReferenced(ctx, p)
		if err != nil {
			return removed, err
		}
		if referenced {
			continue
		}
		deleted, err := s.store.DeleteUpload(ctx, p)
		if err != nil {
			return removed, err
		}
		if !deleted {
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
