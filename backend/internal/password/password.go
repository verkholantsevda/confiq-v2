package password

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const MaxBcryptBytes = 72

var ErrPasswordTooShort = errors.New("password too short")
var ErrPasswordTooLong = errors.New("password exceeds bcrypt's 72-byte limit")

func Validate(value string, minLength int) error {
	if utf8.RuneCountInString(value) < minLength {
		return fmt.Errorf("%w: minimum %d characters", ErrPasswordTooShort, minLength)
	}
	if len([]byte(value)) > MaxBcryptBytes {
		return ErrPasswordTooLong
	}

	return nil
}

func HashPassword(value string, minLength int) (string, error) {
	if err := Validate(value, minLength); err != nil {
		return "", err
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(value),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func CheckPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(password),
	) == nil
}
