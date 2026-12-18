package entity

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
	"unicode/utf8"
)

const (
	// InitialAdminUsername 是首次启动时创建的管理员账号。
	InitialAdminUsername = "admin"
	// InitialAdminDisplayName 是首次启动时管理员的默认显示名称。
	InitialAdminDisplayName = "随记"

	minPasswordLength = 12
	maxPasswordBytes  = 72
)

const (
	lowerLetters = "abcdefghijklmnopqrstuvwxyz"
	upperLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits       = "0123456789"
	punctuation  = "!@#$%^&*()-_=+[]{};:,.?"
)

// User 是认证与账号设置使用的用户模型；PasswordHash 只在登录与改密时读取，
// 由 mapper 保证不会出现在接口响应中。
type User struct {
	ID           int64
	Username     string
	DisplayName  string
	PasswordHash string
}

// NormalizeDisplayName 去除首尾空白并校验显示名称（1～50 个字符）。
func NormalizeDisplayName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > 50 {
		return "", ErrInvalidDisplayName
	}
	return value, nil
}

// ValidateNewPassword 校验新密码：至少 12 个字符，且不超过 bcrypt 的 72 字节上限。
func ValidateNewPassword(password string) error {
	if strings.TrimSpace(password) == "" || utf8.RuneCountInString(password) < minPasswordLength {
		return ErrNewPasswordTooShort
	}
	if len(password) > maxPasswordBytes {
		return ErrNewPasswordTooLong
	}
	return nil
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
