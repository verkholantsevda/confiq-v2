package users

import "errors"

var (
	ErrUserNotFound         = errors.New("user not found")
	ErrUserAlreadyExists    = errors.New("user already exists")
	ErrInvalidUserID        = errors.New("invalid user id")
	ErrDefaultGroupNotFound = errors.New("default group not found")
	ErrTOTPDisabledForUser  = errors.New("totp is disabled for regular users")
	ErrTOTPDisabledForAdmin = errors.New("totp is disabled for administrators")
)
