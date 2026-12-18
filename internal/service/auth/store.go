package auth

import (
	"context"
	"errors"
	"time"

	"github.com/great-magician-01/any-blog/internal/entity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store 使用手写 pgx SQL 实现 UserStore。
type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

const userColumns = "id, username, display_name, password_hash"

func scanUser(row pgx.Row) (*entity.User, error) {
	var u entity.User
	err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) UserByUsername(ctx context.Context, username string) (*entity.User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE username = $1", username))
}

func (s *Store) UserByID(ctx context.Context, id int64) (*entity.User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE id = $1", id))
}

func (s *Store) CreateSession(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		"INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)",
		tokenHash, userID, expiresAt,
	)
	return err
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", tokenHash)
	return err
}

func (s *Store) UpdateDisplayName(ctx context.Context, userID int64, displayName string) (*entity.User, error) {
	var u entity.User
	err := s.pool.QueryRow(ctx,
		"UPDATE users SET display_name = $1 WHERE id = $2 RETURNING id, username, display_name",
		displayName, userID,
	).Scan(&u.ID, &u.Username, &u.DisplayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// ReplacePassword 在同一事务内更新密码哈希、撤销该用户全部旧会话并写入新会话。
func (s *Store) ReplacePassword(ctx context.Context, userID int64, passwordHash, tokenHash string, expiresAt time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "UPDATE users SET password_hash = $2 WHERE id = $1", userID, passwordHash); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM sessions WHERE user_id = $1", userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		"INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)",
		tokenHash, userID, expiresAt,
	); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// UserBySession 校验会话并刷新 last_seen_at。
// 会话最长保留 SESSION_DAYS 天；连续 24 小时没有请求则视为失效。
func (s *Store) UserBySession(ctx context.Context, tokenHash string) (*entity.User, error) {
	var u entity.User
	err := s.pool.QueryRow(ctx,
		`WITH touched AS (
			UPDATE sessions
			SET last_seen_at = now()
			WHERE token_hash = $1
			  AND expires_at > now()
			  AND last_seen_at > now() - interval '24 hours'
			RETURNING user_id
		)
		SELECT u.id, u.username, u.display_name
		FROM touched t
		JOIN users u ON u.id = t.user_id`,
		tokenHash,
	).Scan(&u.ID, &u.Username, &u.DisplayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) PurgeExpiredSessions(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE expires_at <= now() OR last_seen_at <= now() - interval '24 hours'")
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (s *Store) AdminExists(ctx context.Context) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM users WHERE username = $1)", entity.InitialAdminUsername).Scan(&exists)
	return exists, err
}

// CreateInitialAdmin 仅在用户名不存在时创建初始管理员；并发启动也只会有一个插入成功。
func (s *Store) CreateInitialAdmin(ctx context.Context, username, displayName, passwordHash string) (bool, error) {
	var id int64
	err := s.pool.QueryRow(ctx,
		"INSERT INTO users (username, password_hash, display_name) VALUES ($1, $2, $3) ON CONFLICT (username) DO NOTHING RETURNING id",
		username, passwordHash, displayName,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
