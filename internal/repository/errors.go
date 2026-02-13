package repository

import "errors"

var (
	ErrSlugExists = errors.New("slug already exists")
)
