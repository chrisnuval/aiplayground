package domain

import (
	"errors"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict: resource already exists")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden  = errors.New("forbidden")
)
