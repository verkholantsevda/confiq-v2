package configtypes

import "errors"

var (
	ErrConfigTypeNotFound      = errors.New("config type not found")
	ErrConfigTypeAlreadyExists = errors.New("config type already exists")
	ErrConfigTypeInUse         = errors.New("config type is used by configurations; delete them or change their type first")
	ErrInvalidConfigTypeID     = errors.New("invalid config type id")
)
