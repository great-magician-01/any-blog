package posts

import (
	"context"

	"github.com/great-magician-01/any-blog/internal/entity"
)

// PostStore 是文章、分类与标签用例的持久化端口。
type PostStore interface {
	List(ctx context.Context, params entity.ListParams) ([]entity.PostSummary, int, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Post, error)
	GetByID(ctx context.Context, id int64) (*entity.Post, error)
	Create(ctx context.Context, slug string, in entity.PostInput) (int64, error)
	Update(ctx context.Context, id int64, in entity.PostInput) error
	Delete(ctx context.Context, id int64) error
	Categories(ctx context.Context) ([]entity.Category, error)
	Tags(ctx context.Context) ([]entity.Tag, error)
}
