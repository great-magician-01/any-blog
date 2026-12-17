package auth

import (
	"strings"
	"testing"
)

func TestValidateNewPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{name: "too short", password: "12345678901", wantErr: ErrNewPasswordTooShort},
		{name: "whitespace only", password: strings.Repeat(" ", 16), wantErr: ErrNewPasswordTooShort},
		{name: "valid ascii", password: "correct-horse-battery"},
		{name: "valid chinese", password: "一二三四五六七八九十甲乙"},
		{name: "too many bytes", password: strings.Repeat("密", 25), wantErr: ErrNewPasswordTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateNewPassword(tt.password)
			if err != tt.wantErr {
				t.Fatalf("validateNewPassword() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestCookieNamePrefersHostPrefixWhenSecure(t *testing.T) {
	if got := New(nil, true, 7).cookieName(); got != "__Host-"+CookieName {
		t.Fatalf("secure cookie name = %q", got)
	}
	if got := New(nil, false, 7).cookieName(); got != CookieName {
		t.Fatalf("insecure cookie name = %q", got)
	}
}
