#!/usr/bin/env bash
set -euo pipefail

. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/_common.sh"

if [[ $# -lt 2 ]]; then
  echo "usage: $0 <project-dir> <module-name>" >&2
  exit 1
fi

PROJECT_DIR="$1"
MODULE_NAME="$2"
require_project_root "$PROJECT_DIR"

MODULE_DIR="$PROJECT_DIR/internal/modules/$MODULE_NAME"
PKG_NAME="$(normalize_package_name "$MODULE_NAME")"
ROUTE_SEGMENT="$(normalize_route_segment "$MODULE_NAME")"
ROLE_PREFIX="$(normalize_file_name "$MODULE_NAME")"
MODULE_PATH="$(module_path_of_project "$PROJECT_DIR")"
APP_FILE="$PROJECT_DIR/internal/app/app.go"

[[ -n "$PKG_NAME" ]] || fail "unable to derive package name from module name: $MODULE_NAME"
[[ -n "$ROUTE_SEGMENT" ]] || fail "unable to derive route segment from module name: $MODULE_NAME"
[[ -n "$ROLE_PREFIX" ]] || fail "unable to derive role prefix from module name: $MODULE_NAME"
[[ -f "$APP_FILE" ]] || fail "internal/app/app.go not found"
assert_contains_marker "$APP_FILE" "// go-echo-backend-platform:module-imports"
assert_contains_marker "$APP_FILE" "// go-echo-backend-platform:modules"

mkdir -p \
  "$MODULE_DIR/domain" \
  "$MODULE_DIR/application" \
  "$MODULE_DIR/infrastructure" \
  "$MODULE_DIR/interfaces/http"

cat > "$MODULE_DIR/module.go" <<EOF
package $PKG_NAME

import (
	"context"
	"errors"
	"log/slog"

	"github.com/labstack/echo/v4"

	"$MODULE_PATH/internal/modules/$MODULE_NAME/application"
	"$MODULE_PATH/internal/modules/$MODULE_NAME/infrastructure"
	modulehttp "$MODULE_PATH/internal/modules/$MODULE_NAME/interfaces/http"
	"$MODULE_PATH/internal/shared/clock"
	sharedconfig "$MODULE_PATH/internal/shared/config"
	"$MODULE_PATH/internal/shared/ids"
	"$MODULE_PATH/internal/shared/postgres"
	"$MODULE_PATH/internal/shared/redis"
)

type Deps struct {
	Config      sharedconfig.Config
	Logger      *slog.Logger
	Postgres    *postgres.Client
	Redis       *redis.Client
	Clock       clock.Clock
	IDGenerator ids.Generator
}

type backgroundWorker interface {
	Start(ctx context.Context) error
	Close(ctx context.Context) error
}

type Module struct {
	logger  *slog.Logger
	service *application.Service
	workers []backgroundWorker
}

func New(deps Deps) *Module {
	repo := infrastructure.NewRepository(deps.Postgres, deps.Redis)
	service := application.NewService(repo, deps.IDGenerator, deps.Clock)
	workers := []backgroundWorker{
		// go-echo-backend-platform:workers
	}

	return &Module{
		logger:  deps.Logger,
		service: service,
		workers: workers,
	}
}

func (m *Module) Name() string { return "$MODULE_NAME" }

func (m *Module) RegisterRoutes(e *echo.Echo) {
	modulehttp.Register(e, m.service)
}

func (m *Module) Start(ctx context.Context) error {
	for _, worker := range m.workers {
		if err := worker.Start(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (m *Module) Close(ctx context.Context) error {
	var errs []error
	for i := len(m.workers) - 1; i >= 0; i-- {
		if err := m.workers[i].Close(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
EOF

cat > "$MODULE_DIR/domain/entity.go" <<EOF
package domain

import (
	"errors"
	"strings"
	"time"
)

var ErrInvalidName = errors.New("name is required")

type Entity struct {
	ID        string    \`json:"id"\`
	Name      string    \`json:"name"\`
	CreatedAt time.Time \`json:"created_at"\`
}

func NewEntity(id, name string, createdAt time.Time) (Entity, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return Entity{}, ErrInvalidName
	}
	return Entity{
		ID:        id,
		Name:      trimmed,
		CreatedAt: createdAt.UTC(),
	}, nil
}
EOF

cat > "$MODULE_DIR/domain/entity_test.go" <<EOF
package domain

import (
	"testing"
	"time"
)

func TestNewEntityRejectsEmptyName(t *testing.T) {
	_, err := NewEntity("entity-1", "   ", time.Unix(10, 0))
	if err != ErrInvalidName {
		t.Fatalf("expected ErrInvalidName, got %v", err)
	}
}
EOF

cat > "$MODULE_DIR/application/ports.go" <<EOF
package application

import (
	"context"
	"time"

	"$MODULE_PATH/internal/modules/$MODULE_NAME/domain"
)

type Repository interface {
	List(ctx context.Context) ([]domain.Entity, error)
	Create(ctx context.Context, entity domain.Entity) error
}

type IDGenerator interface {
	New() (string, error)
}

type Clock interface {
	Now() time.Time
}
EOF

cat > "$MODULE_DIR/application/errors.go" <<EOF
package application

import "errors"

var ErrUnauthorized = errors.New("unauthorized")
var ErrForbidden = errors.New("forbidden")
EOF

cat > "$MODULE_DIR/application/authz.go" <<EOF
package application

import "$MODULE_PATH/internal/shared/auth"

const (
	RoleAdmin  = "${ROLE_PREFIX}_admin"
	RoleWriter = "${ROLE_PREFIX}_writer"
)

func CanCreate(subject auth.Subject) bool {
	return hasAnyRole(subject, RoleAdmin, RoleWriter)
}

func hasAnyRole(subject auth.Subject, roles ...string) bool {
	if !subject.Authenticated {
		return false
	}

	for _, want := range roles {
		for _, role := range subject.Roles {
			if role == want {
				return true
			}
		}
	}
	return false
}
EOF

cat > "$MODULE_DIR/application/authz_test.go" <<EOF
package application

import (
	"testing"

	"$MODULE_PATH/internal/shared/auth"
)

func TestCanCreateRequiresAllowedRole(t *testing.T) {
	if CanCreate(auth.Subject{Authenticated: true, Roles: []string{"${ROLE_PREFIX}_viewer"}}) {
		t.Fatal("expected create to be forbidden")
	}
	if !CanCreate(auth.Subject{Authenticated: true, Roles: []string{RoleWriter}}) {
		t.Fatal("expected writer role to be allowed")
	}
}
EOF

cat > "$MODULE_DIR/application/service.go" <<EOF
package application

import (
	"context"

	"$MODULE_PATH/internal/modules/$MODULE_NAME/domain"
	"$MODULE_PATH/internal/shared/auth"
)

type Service struct {
	repo  Repository
	ids   IDGenerator
	clock Clock
}

type CreateInput struct {
	Name string \`json:"name"\`
}

func NewService(repo Repository, ids IDGenerator, clock Clock) *Service {
	return &Service{
		repo:  repo,
		ids:   ids,
		clock: clock,
	}
}

func (s *Service) List(ctx context.Context) ([]domain.Entity, error) {
	return s.repo.List(ctx)
}

func (s *Service) Create(ctx context.Context, input CreateInput) (domain.Entity, error) {
	subject, ok := auth.SubjectFromContext(ctx)
	if !ok || !subject.Authenticated {
		return domain.Entity{}, ErrUnauthorized
	}
	if !CanCreate(subject) {
		return domain.Entity{}, ErrForbidden
	}

	id, err := s.ids.New()
	if err != nil {
		return domain.Entity{}, err
	}
	entity, err := domain.NewEntity(id, input.Name, s.clock.Now())
	if err != nil {
		return domain.Entity{}, err
	}
	if err := s.repo.Create(ctx, entity); err != nil {
		return domain.Entity{}, err
	}
	return entity, nil
}
EOF

cat > "$MODULE_DIR/application/service_test.go" <<EOF
package application

import (
	"context"
	"testing"
	"time"

	"$MODULE_PATH/internal/modules/$MODULE_NAME/domain"
	"$MODULE_PATH/internal/shared/auth"
)

type stubRepository struct {
	items []domain.Entity
}

func (r *stubRepository) List(_ context.Context) ([]domain.Entity, error) {
	items := make([]domain.Entity, len(r.items))
	copy(items, r.items)
	return items, nil
}

func (r *stubRepository) Create(_ context.Context, entity domain.Entity) error {
	r.items = append(r.items, entity)
	return nil
}

type fixedIDs struct{}

func (fixedIDs) New() (string, error) { return "generated-id", nil }

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time { return c.now }

func TestServiceCreateRejectsMissingSubject(t *testing.T) {
	repo := &stubRepository{}
	svc := NewService(repo, fixedIDs{}, fixedClock{now: time.Now().UTC()})

	_, err := svc.Create(context.Background(), CreateInput{Name: "created"})
	if err != ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
}

func TestServiceCreateRejectsForbiddenRole(t *testing.T) {
	repo := &stubRepository{}
	svc := NewService(repo, fixedIDs{}, fixedClock{now: time.Now().UTC()})
	ctx := auth.WithSubject(context.Background(), auth.Subject{
		ID:            "user-1",
		Authenticated: true,
		Roles:         []string{"${ROLE_PREFIX}_viewer"},
	})

	_, err := svc.Create(ctx, CreateInput{Name: "created"})
	if err != ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestServiceCreateStoresEntity(t *testing.T) {
	repo := &stubRepository{}
	createdAt := time.Date(2026, time.March, 27, 12, 0, 0, 0, time.UTC)
	svc := NewService(repo, fixedIDs{}, fixedClock{now: createdAt})
	ctx := auth.WithSubject(context.Background(), auth.Subject{
		ID:            "writer-1",
		Authenticated: true,
		Roles:         []string{RoleWriter},
	})

	entity, err := svc.Create(ctx, CreateInput{Name: "created"})
	if err != nil {
		t.Fatalf("create entity: %v", err)
	}
	if entity.ID != "generated-id" {
		t.Fatalf("unexpected id: %s", entity.ID)
	}
	if len(repo.items) != 1 {
		t.Fatalf("expected repository write, got %d items", len(repo.items))
	}
	if repo.items[0].CreatedAt != createdAt {
		t.Fatalf("unexpected timestamp: %s", repo.items[0].CreatedAt)
	}
}
EOF

cat > "$MODULE_DIR/infrastructure/repository.go" <<EOF
package infrastructure

import (
	"context"
	"sync"

	"$MODULE_PATH/internal/modules/$MODULE_NAME/domain"
	"$MODULE_PATH/internal/shared/postgres"
	"$MODULE_PATH/internal/shared/redis"
)

type Repository struct {
	postgres *postgres.Client
	redis    *redis.Client
	mu       sync.RWMutex
	items    []domain.Entity
}

func NewRepository(postgres *postgres.Client, redis *redis.Client) *Repository {
	return &Repository{
		postgres: postgres,
		redis:    redis,
	}
}

func (r *Repository) List(_ context.Context) ([]domain.Entity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]domain.Entity, len(r.items))
	copy(items, r.items)
	return items, nil
}

func (r *Repository) Create(_ context.Context, entity domain.Entity) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.items = append(r.items, entity)
	return nil
}
EOF

cat > "$MODULE_DIR/interfaces/http/dto.go" <<EOF
package http

type createRequest struct {
	Name string \`json:"name"\`
}
EOF

cat > "$MODULE_DIR/interfaces/http/routes.go" <<EOF
package http

import (
	"context"
	stdhttp "net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"$MODULE_PATH/internal/modules/$MODULE_NAME/application"
	"$MODULE_PATH/internal/modules/$MODULE_NAME/domain"
)

type Service interface {
	List(ctx context.Context) ([]domain.Entity, error)
	Create(ctx context.Context, input application.CreateInput) (domain.Entity, error)
	// go-echo-backend-platform:service-methods
}

func Register(e *echo.Echo, svc Service) {
	g := e.Group("/api/v1/$ROUTE_SEGMENT")
	g.Use(middleware.Secure())

	g.GET("", func(c echo.Context) error {
		items, err := svc.List(c.Request().Context())
		if err != nil {
			return err
		}
		return c.JSON(stdhttp.StatusOK, items)
	})

	g.POST("", func(c echo.Context) error {
		var req createRequest
		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(stdhttp.StatusBadRequest, "invalid request body")
		}
		entity, err := svc.Create(c.Request().Context(), application.CreateInput{Name: req.Name})
		if err != nil {
			switch err {
			case application.ErrUnauthorized:
				return echo.NewHTTPError(stdhttp.StatusUnauthorized, err.Error())
			case application.ErrForbidden:
				return echo.NewHTTPError(stdhttp.StatusForbidden, err.Error())
			case domain.ErrInvalidName:
				return echo.NewHTTPError(stdhttp.StatusBadRequest, err.Error())
			default:
				return err
			}
		}
		return c.JSON(stdhttp.StatusCreated, entity)
	})

	// go-echo-backend-platform:endpoints
}
EOF

cat > "$MODULE_DIR/interfaces/http/routes_test.go" <<EOF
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

	"$MODULE_PATH/internal/modules/$MODULE_NAME/application"
	"$MODULE_PATH/internal/modules/$MODULE_NAME/domain"
)

type stubService struct {
	listItems []domain.Entity
	createFn  func(ctx context.Context, input application.CreateInput) (domain.Entity, error)
}

func (s stubService) List(_ context.Context) ([]domain.Entity, error) {
	return s.listItems, nil
}

func (s stubService) Create(ctx context.Context, input application.CreateInput) (domain.Entity, error) {
	if s.createFn != nil {
		return s.createFn(ctx, input)
	}
	return domain.Entity{}, nil
}

// go-echo-backend-platform:test-service-methods

func TestRegisterListReturnsOK(t *testing.T) {
	e := echo.New()
	Register(e, stubService{
		listItems: []domain.Entity{{
			ID:        "entity-1",
			Name:      "created",
			CreatedAt: time.Unix(10, 0).UTC(),
		}},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/$ROUTE_SEGMENT", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("created")) {
		t.Fatalf("expected entity in response: %s", rec.Body.String())
	}
}

func TestRegisterCreateMapsUnauthorized(t *testing.T) {
	e := echo.New()
	Register(e, stubService{
		createFn: func(_ context.Context, input application.CreateInput) (domain.Entity, error) {
			return domain.Entity{}, application.ErrUnauthorized
		},
	})

	body, err := json.Marshal(map[string]string{"name": "created"})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/$ROUTE_SEGMENT", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRegisterCreateMapsForbidden(t *testing.T) {
	e := echo.New()
	Register(e, stubService{
		createFn: func(_ context.Context, input application.CreateInput) (domain.Entity, error) {
			return domain.Entity{}, application.ErrForbidden
		},
	})

	body, err := json.Marshal(map[string]string{"name": "created"})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/$ROUTE_SEGMENT", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRegisterCreateMapsDomainValidationError(t *testing.T) {
	e := echo.New()
	Register(e, stubService{
		createFn: func(_ context.Context, input application.CreateInput) (domain.Entity, error) {
			return domain.Entity{}, domain.ErrInvalidName
		},
	})

	body, err := json.Marshal(map[string]string{"name": "   "})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/$ROUTE_SEGMENT", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}
}
EOF

read -r -d '' import_block <<EOF || true
	$PKG_NAME "$MODULE_PATH/internal/modules/$MODULE_NAME"
EOF

read -r -d '' module_block <<EOF || true
		$PKG_NAME.New($PKG_NAME.Deps{
			Config:      cfg,
			Logger:      log,
			Postgres:    pg,
			Redis:       rd,
			Clock:       clock.RealClock{},
			IDGenerator: ids.RandomGenerator{},
		}),
EOF

insert_block_before_marker "$APP_FILE" "// go-echo-backend-platform:module-imports" "$import_block"
insert_block_before_marker "$APP_FILE" "// go-echo-backend-platform:modules" "$module_block"

gofmt_project "$PROJECT_DIR"
test_project "$PROJECT_DIR"

echo "module scaffold created at $MODULE_DIR"
