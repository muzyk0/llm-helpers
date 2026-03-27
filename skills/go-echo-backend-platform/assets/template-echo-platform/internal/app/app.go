package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	// go-echo-backend-platform:module-imports
	"example.com/yourorg/yourservice/internal/modules/example"
	"example.com/yourorg/yourservice/internal/modules/system"
	"example.com/yourorg/yourservice/internal/shared/clock"
	sharedconfig "example.com/yourorg/yourservice/internal/shared/config"
	"example.com/yourorg/yourservice/internal/shared/health"
	"example.com/yourorg/yourservice/internal/shared/httpx"
	"example.com/yourorg/yourservice/internal/shared/ids"
	"example.com/yourorg/yourservice/internal/shared/logger"
	"example.com/yourorg/yourservice/internal/shared/postgres"
	"example.com/yourorg/yourservice/internal/shared/redis"
	"example.com/yourorg/yourservice/internal/shared/telemetry"

	"github.com/labstack/echo/v4"
)

type App struct {
	cfg       sharedconfig.Config
	logger    *slog.Logger
	echo      *echo.Echo
	server    *http.Server
	modules   []Module
	postgres  *postgres.Client
	redis     *redis.Client
	telemetry *telemetry.Provider
	health    *health.Service
}

func New(cfg sharedconfig.Config) (*App, error) {
	log := logger.New(cfg.Log, cfg.Service.Name, cfg.Service.Environment)
	tel := telemetry.New(cfg.Service.Name, cfg.Service.Version)
	e := httpx.NewServer(cfg.HTTP, cfg.Auth, log, tel)
	pg := postgres.New(cfg.Postgres)
	rd := redis.New(cfg.Redis)
	healthSvc := health.New()

	healthSvc.Add("postgres", cfg.Postgres.Required, pg.Ping)
	healthSvc.Add("redis", cfg.Redis.Required, rd.Ping)

	modules := []Module{
		system.New(system.Deps{
			Config:    cfg,
			Logger:    log,
			Health:    healthSvc,
			Telemetry: tel,
		}),
		example.New(example.Deps{
			Config:      cfg,
			Logger:      log,
			Postgres:    pg,
			Redis:       rd,
			Clock:       clock.RealClock{},
			IDGenerator: ids.RandomGenerator{},
		}),
		// go-echo-backend-platform:modules
	}

	for _, module := range modules {
		module.RegisterRoutes(e)
	}

	server := &http.Server{
		Addr:         cfg.HTTP.Address,
		Handler:      e,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  cfg.HTTP.IdleTimeout,
	}

	return &App{
		cfg:       cfg,
		logger:    log,
		echo:      e,
		server:    server,
		modules:   modules,
		postgres:  pg,
		redis:     rd,
		telemetry: tel,
		health:    healthSvc,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	if err := a.startDependencies(ctx); err != nil {
		return err
	}

	for _, module := range a.modules {
		if err := module.Start(ctx); err != nil {
			return fmt.Errorf("start module %s: %w", module.Name(), err)
		}
	}

	go func() {
		if err := a.echo.StartServer(a.server); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	return a.shutdown()
}

func (a *App) Handler() http.Handler {
	return a.echo
}

func (a *App) startDependencies(ctx context.Context) error {
	if err := a.postgres.Start(ctx); err != nil {
		return fmt.Errorf("start postgres: %w", err)
	}
	if err := a.redis.Start(ctx); err != nil {
		return fmt.Errorf("start redis: %w", err)
	}
	return nil
}

func (a *App) shutdown() error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.cfg.HTTP.ShutdownTimeout)
	defer cancel()

	var shutdownErrs []error

	if err := a.echo.Shutdown(shutdownCtx); err != nil {
		shutdownErrs = append(shutdownErrs, fmt.Errorf("shutdown http server: %w", err))
	}
	for i := len(a.modules) - 1; i >= 0; i-- {
		if err := a.modules[i].Close(shutdownCtx); err != nil {
			shutdownErrs = append(shutdownErrs, fmt.Errorf("close module %s: %w", a.modules[i].Name(), err))
		}
	}

	if err := a.redis.Close(); err != nil {
		shutdownErrs = append(shutdownErrs, fmt.Errorf("close redis: %w", err))
	}
	a.postgres.Close()

	a.logger.Info("application stopped")
	return errors.Join(shutdownErrs...)
}
