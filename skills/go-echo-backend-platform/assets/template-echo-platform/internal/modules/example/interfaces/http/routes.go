package http

import (
	"context"
	stdhttp "net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"example.com/yourorg/yourservice/internal/modules/example/application"
	"example.com/yourorg/yourservice/internal/modules/example/domain"
)

type Service interface {
	ListWidgets(ctx context.Context) ([]domain.Widget, error)
	CreateWidget(ctx context.Context, input application.CreateWidgetInput) (domain.Widget, error)
	// go-echo-backend-platform:service-methods
}

func Register(e *echo.Echo, svc Service) {
	g := e.Group("/api/v1/example")
	g.Use(middleware.Secure())

	registerListWidgets(g, svc)
	registerCreateWidget(g, svc)
	// go-echo-backend-platform:endpoints
}

func registerListWidgets(g *echo.Group, svc Service) {
	g.GET("/widgets", func(c echo.Context) error {
		items, err := svc.ListWidgets(c.Request().Context())
		if err != nil {
			return err
		}
		return c.JSON(stdhttp.StatusOK, items)
	})
}

func registerCreateWidget(g *echo.Group, svc Service) {
	g.POST("/widgets", func(c echo.Context) error {
		var req createWidgetRequest
		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(stdhttp.StatusBadRequest, "invalid request body")
		}

		widget, err := svc.CreateWidget(c.Request().Context(), application.CreateWidgetInput{
			Name: req.Name,
		})
		if err != nil {
			switch err {
			case application.ErrUnauthorized:
				return echo.NewHTTPError(stdhttp.StatusUnauthorized, err.Error())
			case application.ErrForbidden:
				return echo.NewHTTPError(stdhttp.StatusForbidden, err.Error())
			case domain.ErrInvalidWidgetName:
				return echo.NewHTTPError(stdhttp.StatusBadRequest, err.Error())
			default:
				return err
			}
		}

		return c.JSON(stdhttp.StatusCreated, widget)
	})
}
