package entity

import (
	"strings"
	"testing"
)

func TestGeneratePasswordIncludesRequiredCharacterClasses(t *testing.T) {
	for i := 0; i < 100; i++ {
		password, err := GeneratePassword(20)
		if err != nil {
			t.Fatalf("GeneratePassword() error = %v", err)
		}
		if len(password) != 20 {
			t.Fatalf("password length = %d, want 20", len(password))
		}
		for name, chars := range map[string]string{
			"lowercase":   lowerLetters,
			"uppercase":   upperLetters,
			"digit":       digits,
			"punctuation": punctuation,
		} {
			if !strings.ContainsAny(password, chars) {
				t.Errorf("password %q does not contain %s", password, name)
			}
		}
		for _, char := range password {
			if !strings.ContainsRune(lowerLetters+upperLetters+digits+punctuation, char) {
				t.Errorf("password contains unexpected character %q", char)
			}
		}
	}
}

func TestGeneratePasswordRejectsTooShortLength(t *testing.T) {
	if _, err := GeneratePassword(3); err == nil {
		t.Fatal("GeneratePassword(3) expected an error")
	}
}

func TestNormalizeDisplayName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "trim whitespace", input: "  管理员  ", want: "管理员"},
		{name: "empty", input: "   ", wantErr: ErrInvalidDisplayName},
		{name: "fifty runes", input: strings.Repeat("名", 50), want: strings.Repeat("名", 50)},
		{name: "too long", input: strings.Repeat("名", 51), wantErr: ErrInvalidDisplayName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeDisplayName(tt.input)
			if err != tt.wantErr {
				t.Fatalf("NormalizeDisplayName() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("NormalizeDisplayName() = %q, want %q", got, tt.want)
			}
		})
	}
}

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
			err := ValidateNewPassword(tt.password)
			if err != tt.wantErr {
				t.Fatalf("ValidateNewPassword() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
