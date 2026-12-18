package uploads

import (
	"context"
	"time"
)

// UploadStore 是附件记录与清理用例的持久化端口。
type UploadStore interface {
	CreateUpload(ctx context.Context, path, mime string, size int64) error
	OldUploads(ctx context.Context, before time.Time, limit int) ([]string, error)
	IsReferenced(ctx context.Context, path string) (bool, error)
	DeleteUpload(ctx context.Context, path string) (bool, error)
}
