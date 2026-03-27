package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	sharedconfig "example.com/yourorg/yourservice/internal/shared/config"
)

func TestMiddlewareRequiredRejectsMissingSubject(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := Middleware(sharedconfig.AuthConfig{
		Mode:          "required",
		SubjectHeader: "X-Auth-Subject",
		RolesHeader:   "X-Auth-Roles",
	})(func(c echo.Context) error { return c.NoContent(http.StatusOK) })

	err := handler(c)
	if err == nil {
		t.Fatal("expected auth error")
	}
}

func TestMiddlewareInjectsSubject(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Auth-Subject", "user-1")
	req.Header.Set("X-Auth-Roles", "admin, writer")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := Middleware(sharedconfig.AuthConfig{
		Mode:          "optional",
		SubjectHeader: "X-Auth-Subject",
		RolesHeader:   "X-Auth-Roles",
	})(func(c echo.Context) error {
		subject, ok := SubjectFromContext(c.Request().Context())
		if !ok {
			t.Fatal("subject missing from context")
		}
		if subject.ID != "user-1" {
			t.Fatalf("unexpected subject id: %s", subject.ID)
		}
		if len(subject.Roles) != 2 {
			t.Fatalf("unexpected role count: %d", len(subject.Roles))
		}
		if !subject.Authenticated {
			t.Fatal("expected authenticated subject")
		}
		return c.NoContent(http.StatusOK)
	})

	if err := handler(c); err != nil {
		t.Fatalf("run handler: %v", err)
	}
}
