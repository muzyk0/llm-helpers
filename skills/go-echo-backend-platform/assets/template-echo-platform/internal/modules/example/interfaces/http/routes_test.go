package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"

	"example.com/yourorg/yourservice/internal/modules/example/application"
	"example.com/yourorg/yourservice/internal/modules/example/domain"
)

type stubService struct {
	listItems []domain.Widget
	createFn  func(ctx context.Context, input application.CreateWidgetInput) (domain.Widget, error)
}

func (s stubService) ListWidgets(_ context.Context) ([]domain.Widget, error) {
	return s.listItems, nil
}

func (s stubService) CreateWidget(ctx context.Context, input application.CreateWidgetInput) (domain.Widget, error) {
	if s.createFn != nil {
		return s.createFn(ctx, input)
	}
	return domain.Widget{}, nil
}

// go-echo-backend-platform:test-service-methods

func TestRegisterListWidgetsReturnsOK(t *testing.T) {
	e := echo.New()
	Register(e, stubService{
		listItems: []domain.Widget{{
			ID:        "widget-1",
			Name:      "created",
			CreatedAt: time.Unix(10, 0).UTC(),
		}},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/example/widgets", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("created")) {
		t.Fatalf("expected widget in response: %s", rec.Body.String())
	}
}

func TestRegisterCreateWidgetMapsDomainValidationError(t *testing.T) {
	e := echo.New()
	Register(e, stubService{
		createFn: func(_ context.Context, input application.CreateWidgetInput) (domain.Widget, error) {
			return domain.Widget{}, domain.ErrInvalidWidgetName
		},
	})

	body, err := json.Marshal(map[string]string{"name": "   "})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/example/widgets", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRegisterCreateWidgetMapsUnauthorized(t *testing.T) {
	e := echo.New()
	Register(e, stubService{
		createFn: func(_ context.Context, input application.CreateWidgetInput) (domain.Widget, error) {
			return domain.Widget{}, application.ErrUnauthorized
		},
	})

	body, err := json.Marshal(map[string]string{"name": "created"})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/example/widgets", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRegisterCreateWidgetMapsForbidden(t *testing.T) {
	e := echo.New()
	Register(e, stubService{
		createFn: func(_ context.Context, input application.CreateWidgetInput) (domain.Widget, error) {
			return domain.Widget{}, application.ErrForbidden
		},
	})

	body, err := json.Marshal(map[string]string{"name": "created"})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/example/widgets", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}
}
