package example

import (
	"context"
	"errors"
	"log/slog"

	"github.com/labstack/echo/v4"

	"example.com/yourorg/yourservice/internal/modules/example/application"
	"example.com/yourorg/yourservice/internal/modules/example/infrastructure"
	examplehttp "example.com/yourorg/yourservice/internal/modules/example/interfaces/http"
	"example.com/yourorg/yourservice/internal/shared/clock"
	sharedconfig "example.com/yourorg/yourservice/internal/shared/config"
	"example.com/yourorg/yourservice/internal/shared/ids"
	"example.com/yourorg/yourservice/internal/shared/postgres"
	"example.com/yourorg/yourservice/internal/shared/redis"
)

type Deps struct {
	Config      sharedconfig.Config
	Logger      *slog.Logger
	Postgres    *postgres.Client
	Redis       *redis.Client
	Clock       clock.Clock
	IDGenerator ids.Generator
}

type backgroundWorker interface {
	Start(ctx context.Context) error
	Close(ctx context.Context) error
}

type Module struct {
	logger  *slog.Logger
	service *application.Service
	workers []backgroundWorker
}

func New(deps Deps) *Module {
	repo := infrastructure.NewRepository(deps.Postgres, deps.Redis)
	service := application.NewService(repo, deps.IDGenerator, deps.Clock)
	workers := []backgroundWorker{
		// go-echo-backend-platform:workers
	}

	return &Module{
		logger:  deps.Logger,
		service: service,
		workers: workers,
	}
}

func (m *Module) Name() string { return "example" }

func (m *Module) RegisterRoutes(e *echo.Echo) {
	examplehttp.Register(e, m.service)
}

func (m *Module) Start(ctx context.Context) error {
	for _, worker := range m.workers {
		if err := worker.Start(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (m *Module) Close(ctx context.Context) error {
	var errs []error
	for i := len(m.workers) - 1; i >= 0; i-- {
		if err := m.workers[i].Close(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
