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

const CookieName = "suiji_session"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidDisplayName = errors.New("invalid display name")
	ErrUnauthorized       = errors.New("unauthorized")
)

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
	err := s.pool.QueryRow(ctx,
		`SELECT u.id, u.username, u.display_name FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token_hash = $1 AND s.expires_at > now()`,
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

func (s *Service) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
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
		token, err := c.Cookie(CookieName)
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

func Token(c *gin.Context) string {
	token, _ := c.Cookie(CookieName)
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
