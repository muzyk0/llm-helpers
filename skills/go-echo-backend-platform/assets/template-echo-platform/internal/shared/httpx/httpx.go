package httpx

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"example.com/yourorg/yourservice/internal/shared/auth"
	sharedconfig "example.com/yourorg/yourservice/internal/shared/config"
	"example.com/yourorg/yourservice/internal/shared/telemetry"
)

func NewServer(httpCfg sharedconfig.HTTPConfig, authCfg sharedconfig.AuthConfig, log *slog.Logger, telemetryProvider *telemetry.Provider) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.HTTPErrorHandler = errorHandler(log)

	e.Use(
		auth.Middleware(authCfg),
		middleware.RequestIDWithConfig(middleware.RequestIDConfig{
			TargetHeader: echo.HeaderXRequestID,
		}),
		middleware.Recover(),
		middleware.BodyLimit(fmt.Sprintf("%d", httpCfg.MaxBodyBytes)),
		requestLogger(log),
	)

	if telemetryProvider != nil {
		e.Use(telemetryProvider.Middleware())
	}

	return e
}

func requestLogger(log *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			if err != nil {
				c.Error(err)
			}

			route := c.Path()
			if route == "" {
				route = c.Request().URL.Path
			}

			log.Info("http_request",
				"method", c.Request().Method,
				"route", route,
				"status", c.Response().Status,
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", c.Response().Header().Get(echo.HeaderXRequestID),
				"remote_ip", c.RealIP(),
			)

			return nil
		}
	}
}

func errorHandler(log *slog.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}

		status := http.StatusInternalServerError
		message := http.StatusText(status)

		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			status = httpErr.Code
			message = fmt.Sprint(httpErr.Message)
			if status >= http.StatusInternalServerError {
				message = http.StatusText(status)
			}
		}

		log.Error("http_error",
			"status", status,
			"error", err.Error(),
			"request_id", c.Response().Header().Get(echo.HeaderXRequestID),
			"path", c.Request().URL.Path,
		)

		_ = c.JSON(status, map[string]any{
			"error": map[string]any{
				"message":    message,
				"request_id": c.Response().Header().Get(echo.HeaderXRequestID),
			},
		})
	}
}
