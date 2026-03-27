package domain

import (
	"errors"
	"strings"
	"time"
)

var ErrWidgetNotFound = errors.New("widget not found")
var ErrInvalidWidgetName = errors.New("widget name is required")

type Widget struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

func NewWidget(id, name string, createdAt time.Time) (Widget, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return Widget{}, ErrInvalidWidgetName
	}

	return Widget{
		ID:        id,
		Name:      trimmed,
		CreatedAt: createdAt.UTC(),
	}, nil
}
