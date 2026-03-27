package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"example.com/yourorg/yourservice/internal/modules/system/application"
	"example.com/yourorg/yourservice/internal/shared/health"
)

type stubService struct {
	ready health.Report
}

func (s stubService) Health(_ context.Context) map[string]string {
	return map[string]string{"status": "ok"}
}

func (s stubService) Ready(_ context.Context) health.Report {
	return s.ready
}

func (s stubService) Version() application.VersionInfo {
	return application.VersionInfo{
		Service:     "template-service",
		Environment: "test",
		Version:     "dev",
	}
}

func (s stubService) MetricsHandler() http.Handler {
	return promhttp.Handler()
}

func TestRegisterHealthAndVersionRoutes(t *testing.T) {
	e := echo.New()
	Register(e, stubService{ready: health.Report{Status: "ready"}})

	for _, path := range []string{"/health", "/version", "/metrics"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("unexpected status for %s: %d", path, rec.Code)
		}
	}
}

func TestRegisterReadyMapsUnavailable(t *testing.T) {
	e := echo.New()
	Register(e, stubService{ready: health.Report{Status: "degraded"}})

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
}
