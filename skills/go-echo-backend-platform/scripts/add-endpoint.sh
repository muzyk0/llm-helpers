#!/usr/bin/env bash
set -euo pipefail

. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/_common.sh"

if [[ $# -lt 3 ]]; then
  echo "usage: $0 <project-dir> <module-name> <endpoint-name> [method] [path] [access]" >&2
  exit 1
fi

PROJECT_DIR="$1"
MODULE_NAME="$2"
ENDPOINT_NAME="$3"
METHOD="$(printf '%s' "${4:-GET}" | tr '[:lower:]' '[:upper:]')"
PATH_VALUE="${5:-/$(normalize_route_segment "$ENDPOINT_NAME")}"
ACCESS_MODE="$(printf '%s' "${6:-}" | tr '[:upper:]' '[:lower:]')"

require_project_root "$PROJECT_DIR"

MODULE_DIR="$PROJECT_DIR/internal/modules/$MODULE_NAME"
ROUTES_FILE="$MODULE_DIR/interfaces/http/routes.go"
ROUTES_TEST_FILE="$MODULE_DIR/interfaces/http/routes_test.go"
APP_ERRORS_FILE="$MODULE_DIR/application/errors.go"
FILE_NAME="$(normalize_file_name "$ENDPOINT_NAME")"
TYPE_NAME="$(to_pascal_case "$ENDPOINT_NAME")"
STATUS_CODE="stdhttp.StatusOK"
METHOD_CONST="stdhttp.MethodGet"
MODULE_PATH="$(module_path_of_project "$PROJECT_DIR")"
ROLE_PREFIX="$(normalize_file_name "$MODULE_NAME")"

[[ -d "$MODULE_DIR" ]] || fail "module not found: $MODULE_DIR"
[[ -f "$ROUTES_FILE" ]] || fail "routes file not found: $ROUTES_FILE"
assert_contains_marker "$ROUTES_FILE" "// go-echo-backend-platform:service-methods"
assert_contains_marker "$ROUTES_FILE" "// go-echo-backend-platform:endpoints"

if [[ "$PATH_VALUE" != /* ]]; then
  PATH_VALUE="/$PATH_VALUE"
fi

case "$METHOD" in
  POST)
    STATUS_CODE="stdhttp.StatusCreated"
    METHOD_CONST="stdhttp.MethodPost"
    ;;
  GET)
    METHOD_CONST="stdhttp.MethodGet"
    ;;
  PUT)
    METHOD_CONST="stdhttp.MethodPut"
    ;;
  PATCH)
    METHOD_CONST="stdhttp.MethodPatch"
    ;;
  DELETE)
    METHOD_CONST="stdhttp.MethodDelete"
    ;;
  *) fail "unsupported method: $METHOD" ;;
esac

if [[ -z "$ACCESS_MODE" ]]; then
  ACCESS_MODE="protected"
fi

case "$ACCESS_MODE" in
  public|protected) ;;
  *) fail "unsupported access mode: $ACCESS_MODE" ;;
esac

if [[ "$ACCESS_MODE" == "protected" ]]; then
  [[ -d "$PROJECT_DIR/internal/shared/auth" ]] || fail "protected endpoints require internal/shared/auth"
  if [[ ! -f "$APP_ERRORS_FILE" ]]; then
    cat > "$APP_ERRORS_FILE" <<EOF
package application

import "errors"

var ErrUnauthorized = errors.New("unauthorized")
var ErrForbidden = errors.New("forbidden")
EOF
  fi
fi

if [[ "$ACCESS_MODE" == "protected" ]]; then
  cat > "$MODULE_DIR/application/${FILE_NAME}.go" <<EOF
package application

import (
	"context"

	"$MODULE_PATH/internal/shared/auth"
)

type ${TYPE_NAME}Input struct{}

type ${TYPE_NAME}Output struct {
	Status string \`json:"status"\`
}

const (
	${TYPE_NAME}AdminRole  = "${ROLE_PREFIX}_admin"
	${TYPE_NAME}WriterRole = "${ROLE_PREFIX}_writer"
)

func Can${TYPE_NAME}(subject auth.Subject) bool {
	if !subject.Authenticated {
		return false
	}
	for _, role := range subject.Roles {
		switch role {
		case ${TYPE_NAME}AdminRole, ${TYPE_NAME}WriterRole:
			return true
		}
	}
	return false
}

func (s *Service) ${TYPE_NAME}(ctx context.Context, _ ${TYPE_NAME}Input) (${TYPE_NAME}Output, error) {
	subject, ok := auth.SubjectFromContext(ctx)
	if !ok || !subject.Authenticated {
		return ${TYPE_NAME}Output{}, ErrUnauthorized
	}
	if !Can${TYPE_NAME}(subject) {
		return ${TYPE_NAME}Output{}, ErrForbidden
	}
	return ${TYPE_NAME}Output{Status: "todo"}, nil
}
EOF
else
  cat > "$MODULE_DIR/application/${FILE_NAME}.go" <<EOF
package application

import "context"

type ${TYPE_NAME}Input struct{}

type ${TYPE_NAME}Output struct {
	Status string \`json:"status"\`
}

func (s *Service) ${TYPE_NAME}(_ context.Context, _ ${TYPE_NAME}Input) (${TYPE_NAME}Output, error) {
	return ${TYPE_NAME}Output{Status: "todo"}, nil
}
EOF
fi

cat > "$MODULE_DIR/interfaces/http/${FILE_NAME}_handler.go" <<EOF
package http

import (
	stdhttp "net/http"

	"github.com/labstack/echo/v4"

	"$MODULE_PATH/internal/modules/$MODULE_NAME/application"
)

func register${TYPE_NAME}(g *echo.Group, svc Service) {
	g.${METHOD}("$PATH_VALUE", func(c echo.Context) error {
		input := application.${TYPE_NAME}Input{}
EOF

if [[ "$METHOD" == "POST" || "$METHOD" == "PUT" || "$METHOD" == "PATCH" ]]; then
  cat >> "$MODULE_DIR/interfaces/http/${FILE_NAME}_handler.go" <<'EOF'
		if err := c.Bind(&input); err != nil {
			return echo.NewHTTPError(stdhttp.StatusBadRequest, "invalid request body")
		}
EOF
fi

cat >> "$MODULE_DIR/interfaces/http/${FILE_NAME}_handler.go" <<EOF
		out, err := svc.${TYPE_NAME}(c.Request().Context(), input)
		if err != nil {
EOF

if [[ "$ACCESS_MODE" == "protected" ]]; then
  cat >> "$MODULE_DIR/interfaces/http/${FILE_NAME}_handler.go" <<'EOF'
			switch err {
			case application.ErrUnauthorized:
				return echo.NewHTTPError(stdhttp.StatusUnauthorized, err.Error())
			case application.ErrForbidden:
				return echo.NewHTTPError(stdhttp.StatusForbidden, err.Error())
			default:
				return err
			}
EOF
else
  cat >> "$MODULE_DIR/interfaces/http/${FILE_NAME}_handler.go" <<'EOF'
			return err
EOF
fi

cat >> "$MODULE_DIR/interfaces/http/${FILE_NAME}_handler.go" <<EOF
		}
		return c.JSON($STATUS_CODE, out)
	})
}
EOF

FULL_ROUTE="/api/v1/$(normalize_route_segment "$MODULE_NAME")$PATH_VALUE"

read -r -d '' service_method <<EOF || true
	${TYPE_NAME}(ctx context.Context, input application.${TYPE_NAME}Input) (application.${TYPE_NAME}Output, error)
EOF

read -r -d '' route_registration <<EOF || true
	register${TYPE_NAME}(g, svc)
EOF

read -r -d '' test_service_method <<EOF || true
func (s stubService) ${TYPE_NAME}(ctx context.Context, input application.${TYPE_NAME}Input) (application.${TYPE_NAME}Output, error) {
	return application.${TYPE_NAME}Output{}, nil
}
EOF

insert_block_before_marker "$ROUTES_FILE" "// go-echo-backend-platform:service-methods" "$service_method"
insert_block_before_marker "$ROUTES_FILE" "// go-echo-backend-platform:endpoints" "$route_registration"

if [[ -f "$ROUTES_TEST_FILE" ]]; then
  if grep -Fq "// go-echo-backend-platform:test-service-methods" "$ROUTES_TEST_FILE"; then
    insert_block_before_marker "$ROUTES_TEST_FILE" "// go-echo-backend-platform:test-service-methods" "$test_service_method"
  else
    echo "warning: routes test marker missing, skipped stub service update in $ROUTES_TEST_FILE" >&2
  fi
fi

read -r -d '' request_setup <<EOF || true
	body, err := json.Marshal(map[string]any{})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest($METHOD_CONST, "$FULL_ROUTE", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
EOF

read -r -d '' success_test <<EOF || true
package http

import (
	"bytes"
	"context"
	"encoding/json"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	"$MODULE_PATH/internal/modules/$MODULE_NAME/application"
)

type ${FILE_NAME}Stub struct {
	stubService
	fn func(ctx context.Context, input application.${TYPE_NAME}Input) (application.${TYPE_NAME}Output, error)
}

func (s ${FILE_NAME}Stub) ${TYPE_NAME}(ctx context.Context, input application.${TYPE_NAME}Input) (application.${TYPE_NAME}Output, error) {
	if s.fn != nil {
		return s.fn(ctx, input)
	}
	return application.${TYPE_NAME}Output{Status: "todo"}, nil
}

func TestRegister${TYPE_NAME}ReturnsSuccess(t *testing.T) {
	e := echo.New()
	Register(e, ${FILE_NAME}Stub{})

$request_setup
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != ${STATUS_CODE} {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}
}
EOF

cat > "$MODULE_DIR/interfaces/http/${FILE_NAME}_handler_test.go" <<<"$success_test"

if [[ "$ACCESS_MODE" == "protected" ]]; then
  read -r -d '' unauthorized_test <<EOF || true

func TestRegister${TYPE_NAME}MapsUnauthorized(t *testing.T) {
	e := echo.New()
	Register(e, ${FILE_NAME}Stub{
		fn: func(_ context.Context, input application.${TYPE_NAME}Input) (application.${TYPE_NAME}Output, error) {
			return application.${TYPE_NAME}Output{}, application.ErrUnauthorized
		},
	})

$request_setup
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusUnauthorized {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRegister${TYPE_NAME}MapsForbidden(t *testing.T) {
	e := echo.New()
	Register(e, ${FILE_NAME}Stub{
		fn: func(_ context.Context, input application.${TYPE_NAME}Input) (application.${TYPE_NAME}Output, error) {
			return application.${TYPE_NAME}Output{}, application.ErrForbidden
		},
	})

$request_setup
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusForbidden {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}
}
EOF
  printf '%s\n' "$unauthorized_test" >> "$MODULE_DIR/interfaces/http/${FILE_NAME}_handler_test.go"
fi

gofmt_project "$PROJECT_DIR"
test_project "$PROJECT_DIR"

echo "endpoint scaffold created for $MODULE_NAME/$ENDPOINT_NAME ($ACCESS_MODE)"
