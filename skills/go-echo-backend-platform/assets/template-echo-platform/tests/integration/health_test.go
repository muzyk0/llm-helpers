package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"

	"example.com/yourorg/yourservice/internal/app"
)

func TestHealthEndpoint(t *testing.T) {
	cfg := app.Config{
		Service: app.ServiceConfig{
			Name:        "template-service",
			Environment: "test",
			Version:     "dev",
		},
		HTTP: app.HTTPConfig{
			Address:         ":0",
			ReadTimeout:     time.Second,
			WriteTimeout:    time.Second,
			IdleTimeout:     time.Second,
			RequestTimeout:  time.Second,
			ShutdownTimeout: time.Second,
			MaxBodyBytes:    1 << 20,
		},
		Log: app.LogConfig{
			Level:  "error",
			Format: "text",
		},
		Auth: app.AuthConfig{
			Mode:          "optional",
			SubjectHeader: "X-Auth-Subject",
			RolesHeader:   "X-Auth-Roles",
		},
	}

	svc, err := app.New(cfg)
	if err != nil {
		t.Fatalf("create app: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	svc.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
}

func TestVersionAndReadyEndpoints(t *testing.T) {
	cfg := app.Config{
		Service: app.ServiceConfig{
			Name:        "template-service",
			Environment: "test",
			Version:     "dev",
		},
		HTTP: app.HTTPConfig{
			Address:         ":0",
			ReadTimeout:     time.Second,
			WriteTimeout:    time.Second,
			IdleTimeout:     time.Second,
			RequestTimeout:  time.Second,
			ShutdownTimeout: time.Second,
			MaxBodyBytes:    1 << 20,
		},
		Log: app.LogConfig{
			Level:  "error",
			Format: "text",
		},
	}

	svc, err := app.New(cfg)
	if err != nil {
		t.Fatalf("create app: %v", err)
	}

	for _, path := range []string{"/ready", "/version"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()

		svc.Handler().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("unexpected status for %s: %d", path, rec.Code)
		}
	}
}

func TestCreateAndListWidgets(t *testing.T) {
	cfg := app.Config{
		Service: app.ServiceConfig{
			Name:        "template-service",
			Environment: "test",
			Version:     "dev",
		},
		HTTP: app.HTTPConfig{
			Address:         ":0",
			ReadTimeout:     time.Second,
			WriteTimeout:    time.Second,
			IdleTimeout:     time.Second,
			RequestTimeout:  time.Second,
			ShutdownTimeout: time.Second,
			MaxBodyBytes:    1 << 20,
		},
		Log: app.LogConfig{
			Level:  "error",
			Format: "text",
		},
	}

	svc, err := app.New(cfg)
	if err != nil {
		t.Fatalf("create app: %v", err)
	}

	body, err := json.Marshal(map[string]string{"name": "created"})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/example/widgets", bytes.NewReader(body))
	createReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	createReq.Header.Set("X-Auth-Subject", "writer-1")
	createReq.Header.Set("X-Auth-Roles", "example_writer")
	createRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("unexpected create status: %d body=%s", createRec.Code, createRec.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/example/widgets", nil)
	listRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("unexpected list status: %d", listRec.Code)
	}
	if !bytes.Contains(listRec.Body.Bytes(), []byte("created")) {
		t.Fatalf("expected created widget in response: %s", listRec.Body.String())
	}
}
