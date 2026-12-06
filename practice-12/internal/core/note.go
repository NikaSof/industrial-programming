package core

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("note not found")
var ErrInvalid = errors.New("invalid note data")

type Note struct {
	ID        int64      `json:"id" example:"1"`
	Title     string     `json:"title" example:"Первая заметка"`
	Content   string     `json:"content" example:"Это тест REST API"`
	CreatedAt time.Time  `json:"createdAt" example:"2026-12-06T12:00:00Z"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty" example:"2026-12-06T12:05:00Z"`
}
