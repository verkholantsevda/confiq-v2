package users

import (
	"errors"
	"net/http"

	"confiq/internal/groups"
	"confiq/internal/httpx"
	"confiq/internal/password"
)

func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrUserAlreadyExists):
		httpx.BadRequest(w, err.Error())

	case errors.Is(err, ErrUserNotFound):
		httpx.NotFound(w, err.Error())

	case errors.Is(err, ErrInvalidUserID):
		httpx.BadRequest(w, err.Error())

	case errors.Is(err, groups.ErrGroupNotFound):
		httpx.BadRequest(w, err.Error())

	case errors.Is(err, password.ErrPasswordTooShort), errors.Is(err, password.ErrPasswordTooLong):
		httpx.BadRequest(w, err.Error())

	default:
		httpx.InternalServerError(w, err)
	}
}
