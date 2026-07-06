package repository

import "errors"

var (
	// ErrNotFound is returned when a requested record does not exist.
	ErrNotFound = errors.New("record not found")
	// ErrConflict is returned when a unique constraint is violated (e.g. duplicate email).
	ErrConflict = errors.New("record already exists")
	// ErrInsufficientStock is returned when an order requests more units than available.
	ErrInsufficientStock = errors.New("insufficient stock")
)
