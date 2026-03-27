package infrastructure

import (
	"context"
	"sync"

	"example.com/yourorg/yourservice/internal/modules/example/domain"
	"example.com/yourorg/yourservice/internal/shared/postgres"
	"example.com/yourorg/yourservice/internal/shared/redis"
)

type Repository struct {
	postgres *postgres.Client
	redis    *redis.Client
	mu       sync.RWMutex
	items    []domain.Widget
}

func NewRepository(postgres *postgres.Client, redis *redis.Client) *Repository {
	return &Repository{
		postgres: postgres,
		redis:    redis,
		items: []domain.Widget{
			{
				ID:   "widget-1",
				Name: "starter",
			},
		},
	}
}

func (r *Repository) List(_ context.Context) ([]domain.Widget, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]domain.Widget, len(r.items))
	copy(items, r.items)
	return items, nil
}

func (r *Repository) Create(_ context.Context, widget domain.Widget) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.items = append(r.items, widget)
	return nil
}
