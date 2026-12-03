package groups

import "errors"

var (
	ErrGroupNotFound         = errors.New("group not found")
	ErrGroupAlreadyExists    = errors.New("group already exists")
	ErrDefaultGroupProtected = errors.New("the Default group is managed by the system and cannot be renamed or deleted")
	ErrInvalidGroupID        = errors.New("invalid group id")
)
