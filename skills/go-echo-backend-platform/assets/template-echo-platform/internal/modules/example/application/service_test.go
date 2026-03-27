package application

import (
	"context"
	"testing"
	"time"

	"example.com/yourorg/yourservice/internal/modules/example/domain"
	"example.com/yourorg/yourservice/internal/shared/auth"
)

type stubRepo struct {
	items []domain.Widget
}

func (r *stubRepo) List(context.Context) ([]domain.Widget, error) {
	items := make([]domain.Widget, len(r.items))
	copy(items, r.items)
	return items, nil
}

func (r *stubRepo) Create(_ context.Context, widget domain.Widget) error {
	r.items = append(r.items, widget)
	return nil
}

type stubIDs struct{}

func (stubIDs) New() (string, error) { return "generated-id", nil }

type stubClock struct{}

func (stubClock) Now() time.Time { return time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC) }

func TestCreateWidgetRejectsMissingSubject(t *testing.T) {
	repo := &stubRepo{}
	svc := NewService(repo, stubIDs{}, stubClock{})

	_, err := svc.CreateWidget(context.Background(), CreateWidgetInput{Name: "starter"})
	if err != ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
}

func TestCreateWidgetRejectsForbiddenRole(t *testing.T) {
	repo := &stubRepo{}
	svc := NewService(repo, stubIDs{}, stubClock{})
	ctx := auth.WithSubject(context.Background(), auth.Subject{
		ID:            "user-1",
		Authenticated: true,
		Roles:         []string{"example_viewer"},
	})

	_, err := svc.CreateWidget(ctx, CreateWidgetInput{Name: "starter"})
	if err != ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestCreateWidget(t *testing.T) {
	repo := &stubRepo{}
	svc := NewService(repo, stubIDs{}, stubClock{})
	ctx := auth.WithSubject(context.Background(), auth.Subject{
		ID:            "writer-1",
		Authenticated: true,
		Roles:         []string{RoleWriter},
	})

	widget, err := svc.CreateWidget(ctx, CreateWidgetInput{Name: "starter"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if widget.ID != "generated-id" {
		t.Fatalf("unexpected id: %s", widget.ID)
	}
	if len(repo.items) != 1 {
		t.Fatalf("unexpected repo size: %d", len(repo.items))
	}
}
