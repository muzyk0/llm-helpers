package system

import (
	"context"
	"log/slog"

	"github.com/labstack/echo/v4"

	"example.com/yourorg/yourservice/internal/modules/system/application"
	systemhttp "example.com/yourorg/yourservice/internal/modules/system/interfaces/http"
	sharedconfig "example.com/yourorg/yourservice/internal/shared/config"
	"example.com/yourorg/yourservice/internal/shared/health"
	"example.com/yourorg/yourservice/internal/shared/telemetry"
)

type Deps struct {
	Config    sharedconfig.Config
	Logger    *slog.Logger
	Health    *health.Service
	Telemetry *telemetry.Provider
}

type Module struct {
	logger  *slog.Logger
	service *application.Service
}

func New(deps Deps) *Module {
	service := application.NewService(deps.Config, deps.Health, deps.Telemetry.Handler())
	return &Module{
		logger:  deps.Logger,
		service: service,
	}
}

func (m *Module) Name() string { return "system" }

func (m *Module) RegisterRoutes(e *echo.Echo) {
	systemhttp.Register(e, m.service)
}

func (m *Module) Start(_ context.Context) error { return nil }

func (m *Module) Close(_ context.Context) error { return nil }
