package store

import "errors"

var (
	ErrNotFound    = errors.New("store: not found")
	ErrInvalid     = errors.New("store: invalid")
	ErrUnavailable = errors.New("store: unavailable") // not enough stock
)
