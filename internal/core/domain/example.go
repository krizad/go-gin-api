package domain

import (
	"errors"
	"time"
)

type Example struct {
	ID        int64
	Name      string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

var (
	ErrExampleNotFound    = errors.New("example not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
)
