package password

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateUsesCharacterCount(t *testing.T) {
	if err := Validate("пароль123", 9); err != nil {
		t.Fatalf("expected 9 unicode characters to be accepted, got %v", err)
	}
	if err := Validate("пароль", 7); !errors.Is(err, ErrPasswordTooShort) {
		t.Fatalf("expected ErrPasswordTooShort, got %v", err)
	}
}

func TestValidateRejectsPasswordsOverBcryptByteLimit(t *testing.T) {
	if err := Validate(strings.Repeat("a", MaxBcryptBytes+1), 10); !errors.Is(err, ErrPasswordTooLong) {
		t.Fatalf("expected ErrPasswordTooLong, got %v", err)
	}
}

func TestHashPasswordEnforcesMinimumLength(t *testing.T) {
	if _, err := HashPassword("short", 10); !errors.Is(err, ErrPasswordTooShort) {
		t.Fatalf("expected ErrPasswordTooShort, got %v", err)
	}
}
