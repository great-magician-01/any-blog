package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	InitialAdminUsername  = "admin"
	initialDisplayName    = "随记"
	initialPasswordLength = 20
)

const (
	lowerLetters = "abcdefghijklmnopqrstuvwxyz"
	upperLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits       = "0123456789"
	punctuation  = "!@#$%^&*()-_=+[]{};:,.?"
)

// EnsureInitialAdmin 仅在 admin 不存在时创建账号。并发启动也只会有一个插入成功。
// 返回的明文密码只在创建成功时非空，由启动入口负责打印一次。
func EnsureInitialAdmin(ctx context.Context, pool *pgxpool.Pool) (password string, created bool, err error) {
	password, err = GeneratePassword(initialPasswordLength)
	if err != nil {
		return "", false, fmt.Errorf("生成初始密码: %w", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", false, fmt.Errorf("哈希初始密码: %w", err)
	}

	var id int64
	query := "INSERT INTO users (username, password_hash, display_name) VALUES ($1, $2, $3) ON CONFLICT (username) DO NOTHING RETURNING id"
	err = pool.QueryRow(ctx, query, InitialAdminUsername, string(hash), initialDisplayName).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("写入初始管理员: %w", err)
	}
	return password, true, nil
}

// GeneratePassword 使用 crypto/rand 生成包含大小写字母、数字和标点的密码。
func GeneratePassword(length int) (string, error) {
	if length < 4 {
		return "", errors.New("密码长度至少为 4")
	}
	groups := []string{lowerLetters, upperLetters, digits, punctuation}
	all := lowerLetters + upperLetters + digits + punctuation
	password := make([]byte, 0, length)
	for _, group := range groups {
		if err := appendRandomChar(&password, group); err != nil {
			return "", err
		}
	}
	for len(password) < length {
		if err := appendRandomChar(&password, all); err != nil {
			return "", err
		}
	}
	for i := len(password) - 1; i > 0; i-- {
		j, err := randomIndex(i + 1)
		if err != nil {
			return "", err
		}
		password[i], password[j] = password[j], password[i]
	}
	return string(password), nil
}

func appendRandomChar(dst *[]byte, chars string) error {
	i, err := randomIndex(len(chars))
	if err != nil {
		return err
	}
	*dst = append(*dst, chars[i])
	return nil
}

func randomIndex(max int) (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(n.Int64()), nil
}
