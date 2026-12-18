package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/great-magician-01/any-blog/internal/entity"
)

type fakeUserStore struct {
	UserStore
	user          *entity.User
	err           error
	replacedHash  string
	replacedToken string
}

func (f *fakeUserStore) UserByUsername(context.Context, string) (*entity.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.user, nil
}

func (f *fakeUserStore) UserByID(context.Context, int64) (*entity.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.user, nil
}

func (f *fakeUserStore) CreateSession(context.Context, int64, string, time.Time) error {
	return nil
}

func (f *fakeUserStore) ReplacePassword(_ context.Context, _ int64, passwordHash, tokenHash string, _ time.Time) error {
	f.replacedHash = passwordHash
	f.replacedToken = tokenHash
	return nil
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	svc := New(&fakeUserStore{err: entity.ErrNotFound}, 7)
	_, _, err := svc.Login(context.Background(), "admin", "wrong")
	var apiErr *entity.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 401 || apiErr.Code != "invalid_credentials" {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdateDisplayNameValidation(t *testing.T) {
	svc := New(&fakeUserStore{}, 7)
	_, err := svc.UpdateDisplayName(context.Background(), 1, "   ")
	var apiErr *entity.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 400 || !strings.Contains(apiErr.Message, "显示名称需为") {
		t.Fatalf("err = %v", err)
	}
}

func TestChangePasswordValidatesInput(t *testing.T) {
	hash, err := HashPassword("current-password-123")
	if err != nil {
		t.Fatal(err)
	}
	store := &fakeUserStore{user: &entity.User{ID: 1, Username: "admin", PasswordHash: hash}}
	svc := New(store, 7)

	if _, err := svc.ChangePassword(context.Background(), 1, "wrong", "new-password-456"); err == nil || !strings.Contains(err.Error(), "当前密码不正确") {
		t.Fatalf("wrong current password err = %v", err)
	}
	if _, err := svc.ChangePassword(context.Background(), 1, "current-password-123", "short"); err == nil || !strings.Contains(err.Error(), "至少需要 12 个字符") {
		t.Fatalf("short new password err = %v", err)
	}
	if _, err := svc.ChangePassword(context.Background(), 1, "current-password-123", "current-password-123"); err == nil || !strings.Contains(err.Error(), "不能与当前密码相同") {
		t.Fatalf("same password err = %v", err)
	}
	token, err := svc.ChangePassword(context.Background(), 1, "current-password-123", "new-password-456")
	if err != nil || token == "" {
		t.Fatalf("token = %q, err = %v", token, err)
	}
	if store.replacedHash == "" || store.replacedToken != HashToken(token) {
		t.Fatalf("store not updated correctly")
	}
}

func TestAuthenticateEmptyToken(t *testing.T) {
	svc := New(&fakeUserStore{}, 7)
	if _, err := svc.Authenticate(context.Background(), ""); !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}
