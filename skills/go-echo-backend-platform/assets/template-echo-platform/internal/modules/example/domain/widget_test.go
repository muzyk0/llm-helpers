package domain

import (
	"testing"
	"time"
)

func TestNewWidgetRejectsEmptyName(t *testing.T) {
	_, err := NewWidget("id-1", "   ", time.Now())
	if err != ErrInvalidWidgetName {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewWidgetBuildsEntity(t *testing.T) {
	widget, err := NewWidget("id-1", "starter", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if widget.Name != "starter" {
		t.Fatalf("unexpected name: %s", widget.Name)
	}
	if widget.ID != "id-1" {
		t.Fatalf("unexpected id: %s", widget.ID)
	}
}
