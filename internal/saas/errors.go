package saas

import "errors"

var (
	ErrNotFound      = errors.New("saas: not found")
	ErrInvalidInput  = errors.New("saas: invalid input")
	ErrInvalidEmail  = errors.New("saas: invalid email")
	ErrEmailExists   = errors.New("saas: email already exists")
	ErrSlugExists    = errors.New("saas: mailbox slug already exists")
	ErrInvalidSlug   = errors.New("saas: invalid mailbox slug")
)
