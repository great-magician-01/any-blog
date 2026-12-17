package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	CookieName = "suiji_session"

	// HTTPS 模式下使用 __Host- 前缀，要求 Secure、Path=/ 且不带 Domain。
	secureCookiePrefix = "__Host-"

	minPasswordLength = 12
	maxPasswordBytes  = 72
)

var (
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidDisplayName  = errors.New("invalid display name")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrWrongPassword       = errors.New("wrong password")
	ErrNewPasswordTooShort = errors.New("new password too short")
	ErrNewPasswordTooLong  = errors.New("new password too long")
	ErrNewPasswordSame     = errors.New("new password same as old")
)

// dummyPasswordHash 用于用户名不存在时仍执行一次 bcrypt 比对，避免通过响应耗时枚举用户名。
var dummyPasswordHash = func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("suiji-dummy-password-for-timing"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return hash
}()

// User 是登录后返回给前端的账号信息。
type User struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

// Service 负责登录、会话与鉴权中间件。会话只存 token 的哈希。
type Service struct {
	pool   *pgxpool.Pool
	secure bool
	ttl    time.Duration
}

func New(pool *pgxpool.Pool, secure bool, days int) *Service {
	if days <= 0 {
		days = 7
	}
	return &Service{pool: pool, secure: secure, ttl: time.Duration(days) * 24 * time.Hour}
}

func (s *Service) Login(ctx context.Context, w http.ResponseWriter, username, password string) (*User, error) {
	var u User
	var hash string
	err := s.pool.QueryRow(ctx,
		`SELECT id, username, display_name, password_hash FROM users WHERE username = $1`,
		username,
	).Scan(&u.ID, &u.Username, &u.DisplayName, &hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(password))
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := newToken()
	if err != nil {
		return nil, err
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		hashToken(token), u.ID, time.Now().Add(s.ttl),
	); err != nil {
		return nil, err
	}
	s.setCookie(w, token, int(s.ttl.Seconds()))
	return &u, nil
}

func (s *Service) UpdateDisplayName(ctx context.Context, userID int64, displayName string) (*User, error) {
	displayName, err := normalizeDisplayName(displayName)
	if err != nil {
		return nil, err
	}
	var u User
	err = s.pool.QueryRow(ctx,
		`UPDATE users SET display_name = $1 WHERE id = $2 RETURNING id, username, display_name`,
		displayName, userID,
	).Scan(&u.ID, &u.Username, &u.DisplayName)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// ChangePassword 校验当前密码后更新为新密码，撤销该用户全部旧会话，并重新签发当前设备的会话。
func (s *Service) ChangePassword(ctx context.Context, w http.ResponseWriter, userID int64, oldPassword, newPassword string) error {
	var currentHash string
	err := s.pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&currentHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnauthorized
		}
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(oldPassword)) != nil {
		return ErrWrongPassword
	}
	if err := validateNewPassword(newPassword); err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(newPassword)) == nil {
		return ErrNewPasswordSame
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	token, err := newToken()
	if err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, userID, string(hash)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		hashToken(token), userID, time.Now().Add(s.ttl),
	); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.setCookie(w, token, int(s.ttl.Seconds()))
	return nil
}

func validateNewPassword(password string) error {
	if strings.TrimSpace(password) == "" || utf8.RuneCountInString(password) < minPasswordLength {
		return ErrNewPasswordTooShort
	}
	if len(password) > maxPasswordBytes {
		return ErrNewPasswordTooLong
	}
	return nil
}

func normalizeDisplayName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > 50 {
		return "", ErrInvalidDisplayName
	}
	return value, nil
}

func (s *Service) Logout(ctx context.Context, w http.ResponseWriter, token string) {
	if token != "" {
		_, _ = s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hashToken(token))
	}
	s.setCookie(w, "", -1)
}

func (s *Service) Authenticate(ctx context.Context, token string) (*User, error) {
	if token == "" {
		return nil, ErrUnauthorized
	}
	var u User
	// 会话最长保留 SESSION_DAYS 天；连续 24 小时没有请求则视为失效，并在校验时刷新 last_seen_at。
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
		hashToken(token),
	).Scan(&u.ID, &u.Username, &u.DisplayName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}
	return &u, nil
}

// PurgeExpiredSessions 删除已过期的会话记录，由启动和定时维护任务调用。
func PurgeExpiredSessions(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	tag, err := pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= now() OR last_seen_at <= now() - interval '24 hours'`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (s *Service) cookieName() string {
	if s.secure {
		return secureCookiePrefix + CookieName
	}
	return CookieName
}

func (s *Service) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.cookieName(),
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.secure,
		MaxAge:   maxAge,
	})
}

// RequireAuth 保护所有业务接口。
func (s *Service) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(s.cookieName())
		if err != nil || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		user, err := s.Authenticate(c.Request.Context(), token)
		if err != nil {
			s.setCookie(c.Writer, "", -1)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录已过期"})
			return
		}
		c.Set("user", user)
		c.Next()
	}
}

func Current(c *gin.Context) *User {
	if v, ok := c.Get("user"); ok {
		if u, ok := v.(*User); ok {
			return u
		}
	}
	return nil
}

// Token 返回当前请求携带的会话令牌。
func (s *Service) Token(c *gin.Context) string {
	token, _ := c.Cookie(s.cookieName())
	return token
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
