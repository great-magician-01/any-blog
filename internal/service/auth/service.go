// Package auth 实现登录、会话与账号设置等认证用例。
package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/great-magician-01/any-blog/internal/entity"
)

// Service 负责登录、会话与账号设置；只返回领域结果，不接触 HTTP 细节。
type Service struct {
	users UserStore
	ttl   time.Duration
}

// New 装配认证服务；days <= 0 时使用 7 天会话有效期。
func New(users UserStore, days int) *Service {
	if days <= 0 {
		days = 7
	}
	return &Service{users: users, ttl: time.Duration(days) * 24 * time.Hour}
}

// SessionTTL 返回配置的会话最长有效期。
func (s *Service) SessionTTL() time.Duration { return s.ttl }

// Login 校验账号密码并创建会话，返回用户与原始会话令牌（由 handler 写入 Cookie）。
func (s *Service) Login(ctx context.Context, username, password string) (*entity.User, string, error) {
	user, err := s.users.UserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			burnPasswordTime(password)
			return nil, "", entity.NewAPIError(http.StatusUnauthorized, "invalid_credentials", "用户名或密码不正确")
		}
		return nil, "", err
	}
	if !VerifyPassword(user.PasswordHash, password) {
		return nil, "", entity.NewAPIError(http.StatusUnauthorized, "invalid_credentials", "用户名或密码不正确")
	}
	token, err := NewToken()
	if err != nil {
		return nil, "", err
	}
	if err := s.users.CreateSession(ctx, user.ID, HashToken(token), time.Now().Add(s.ttl)); err != nil {
		return nil, "", err
	}
	user.PasswordHash = ""
	return user, token, nil
}

// UpdateDisplayName 校验并更新当前用户的显示名称。
func (s *Service) UpdateDisplayName(ctx context.Context, userID int64, displayName string) (*entity.User, error) {
	name, err := entity.NormalizeDisplayName(displayName)
	if err != nil {
		return nil, entity.BadRequest("invalid_display_name", "显示名称需为 1～50 个字符")
	}
	user, err := s.users.UpdateDisplayName(ctx, userID, name)
	if errors.Is(err, entity.ErrNotFound) {
		return nil, entity.Unauthorized("请先登录")
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// ChangePassword 校验当前密码后更新为新密码，撤销该用户全部旧会话并签发当前设备的新令牌。
func (s *Service) ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) (string, error) {
	user, err := s.users.UserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return "", entity.Unauthorized("请先登录")
		}
		return "", err
	}
	if !VerifyPassword(user.PasswordHash, oldPassword) {
		return "", entity.BadRequest("invalid_current_password", "当前密码不正确")
	}
	if err := entity.ValidateNewPassword(newPassword); err != nil {
		if errors.Is(err, entity.ErrNewPasswordTooLong) {
			return "", entity.BadRequest("invalid_new_password", "新密码过长（最多 72 字节）")
		}
		return "", entity.BadRequest("invalid_new_password", "新密码至少需要 12 个字符")
	}
	if VerifyPassword(user.PasswordHash, newPassword) {
		return "", entity.BadRequest("invalid_new_password", "新密码不能与当前密码相同")
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return "", err
	}
	token, err := NewToken()
	if err != nil {
		return "", err
	}
	if err := s.users.ReplacePassword(ctx, userID, hash, HashToken(token), time.Now().Add(s.ttl)); err != nil {
		return "", err
	}
	return token, nil
}

// Logout 删除当前令牌对应的会话记录；令牌为空时视为已退出。
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.users.DeleteSession(ctx, HashToken(token))
}

// Authenticate 按原始令牌解析用户，并使 last_seen_at 滑动续期。
func (s *Service) Authenticate(ctx context.Context, token string) (*entity.User, error) {
	if token == "" {
		return nil, entity.ErrNotFound
	}
	return s.users.UserBySession(ctx, HashToken(token))
}

// PurgeExpiredSessions 删除已过期或超过 24 小时无请求的会话，由启动与定时维护任务调用。
func (s *Service) PurgeExpiredSessions(ctx context.Context) (int64, error) {
	return s.users.PurgeExpiredSessions(ctx)
}

// AdminExists 报告初始管理员账号是否已存在。
func (s *Service) AdminExists(ctx context.Context) (bool, error) {
	return s.users.AdminExists(ctx)
}

// CreateInitialAdmin 仅在账号不存在时创建初始管理员。
func (s *Service) CreateInitialAdmin(ctx context.Context, username, displayName, passwordHash string) (bool, error) {
	return s.users.CreateInitialAdmin(ctx, username, displayName, passwordHash)
}
