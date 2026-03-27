package http

import (
	"context"
	stdhttp "net/http"

	"example.com/yourorg/yourservice/internal/modules/system/application"
	"example.com/yourorg/yourservice/internal/shared/health"
	"github.com/labstack/echo/v4"
)

type Service interface {
	Health(ctx context.Context) map[string]string
	Ready(ctx context.Context) health.Report
	Version() application.VersionInfo
	MetricsHandler() stdhttp.Handler
}

func Register(e *echo.Echo, svc Service) {
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(stdhttp.StatusOK, svc.Health(c.Request().Context()))
	})

	e.GET("/ready", func(c echo.Context) error {
		report := svc.Ready(c.Request().Context())
		if report.Status != "ready" {
			return c.JSON(stdhttp.StatusServiceUnavailable, report)
		}
		return c.JSON(stdhttp.StatusOK, report)
	})

	e.GET("/version", func(c echo.Context) error {
		return c.JSON(stdhttp.StatusOK, svc.Version())
	})

	e.GET("/metrics", echo.WrapHandler(svc.MetricsHandler()))
}
