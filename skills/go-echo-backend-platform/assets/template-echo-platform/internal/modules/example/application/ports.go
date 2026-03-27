package application

import (
	"context"
	"time"

	"example.com/yourorg/yourservice/internal/modules/example/domain"
)

type WidgetRepository interface {
	List(ctx context.Context) ([]domain.Widget, error)
	Create(ctx context.Context, widget domain.Widget) error
}

type IDGenerator interface {
	New() (string, error)
}

type Clock interface {
	Now() time.Time
}
