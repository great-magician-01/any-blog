package auth

import (
	"context"
	"time"

	"github.com/great-magician-01/any-blog/internal/entity"
)

// UserStore 是认证与账号设置用例的持久化端口。
type UserStore interface {
	UserByUsername(ctx context.Context, username string) (*entity.User, error)
	UserByID(ctx context.Context, id int64) (*entity.User, error)
	UserBySession(ctx context.Context, tokenHash string) (*entity.User, error)
	CreateSession(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error
	DeleteSession(ctx context.Context, tokenHash string) error
	UpdateDisplayName(ctx context.Context, userID int64, displayName string) (*entity.User, error)
	ReplacePassword(ctx context.Context, userID int64, passwordHash, tokenHash string, expiresAt time.Time) error
	PurgeExpiredSessions(ctx context.Context) (int64, error)
	AdminExists(ctx context.Context) (bool, error)
	CreateInitialAdmin(ctx context.Context, username, displayName, passwordHash string) (bool, error)
}
