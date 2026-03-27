package app

import (
	"context"

	"github.com/labstack/echo/v4"
)

type Module interface {
	Name() string
	RegisterRoutes(e *echo.Echo)
	Start(ctx context.Context) error
	Close(ctx context.Context) error
}
