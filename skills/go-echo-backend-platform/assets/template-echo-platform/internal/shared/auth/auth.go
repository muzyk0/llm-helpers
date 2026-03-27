package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	sharedconfig "example.com/yourorg/yourservice/internal/shared/config"
)

type Subject struct {
	ID            string   `json:"id"`
	Roles         []string `json:"roles,omitempty"`
	Authenticated bool     `json:"authenticated"`
}

type subjectKey struct{}

func WithSubject(ctx context.Context, subject Subject) context.Context {
	return context.WithValue(ctx, subjectKey{}, subject)
}

func SubjectFromContext(ctx context.Context) (Subject, bool) {
	subject, ok := ctx.Value(subjectKey{}).(Subject)
	return subject, ok
}

func Middleware(cfg sharedconfig.AuthConfig) echo.MiddlewareFunc {
	cfg = normalizeConfig(cfg)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			subjectValue := strings.TrimSpace(c.Request().Header.Get(cfg.SubjectHeader))
			rolesValue := strings.TrimSpace(c.Request().Header.Get(cfg.RolesHeader))

			if subjectValue == "" {
				switch cfg.Mode {
				case "required":
					return echo.NewHTTPError(http.StatusUnauthorized, "missing authenticated subject")
				case "optional", "disabled":
					ctx := WithSubject(c.Request().Context(), Subject{})
					c.SetRequest(c.Request().WithContext(ctx))
					return next(c)
				default:
					return echo.NewHTTPError(http.StatusInternalServerError, "unsupported auth mode")
				}
			}

			subject := Subject{
				ID:            subjectValue,
				Roles:         splitRoles(rolesValue),
				Authenticated: true,
			}
			ctx := WithSubject(c.Request().Context(), subject)
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	}
}

func normalizeConfig(cfg sharedconfig.AuthConfig) sharedconfig.AuthConfig {
	if cfg.Mode == "" {
		cfg.Mode = "disabled"
	}
	if cfg.SubjectHeader == "" {
		cfg.SubjectHeader = "X-Auth-Subject"
	}
	if cfg.RolesHeader == "" {
		cfg.RolesHeader = "X-Auth-Roles"
	}
	return cfg
}

func splitRoles(raw string) []string {
	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, ",")
	roles := make([]string, 0, len(parts))
	for _, part := range parts {
		role := strings.TrimSpace(part)
		if role != "" {
			roles = append(roles, role)
		}
	}
	return roles
}
