package domain

import "errors"

var (
	ErrForbidden        = errors.New("forbidden")
	ErrInternal         = errors.New("internal error")
	ErrInvalidToken     = errors.New("invalid token")
	ErrNotFound         = errors.New("notification not found")
	ErrTemplateNotFound = errors.New("notification template not found")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrValidation       = errors.New("validation error")
)
