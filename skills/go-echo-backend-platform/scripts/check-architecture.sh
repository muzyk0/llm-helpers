#!/usr/bin/env bash
set -euo pipefail

. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/_common.sh"

PROJECT_DIR="${1:-.}"
STRICT="${STRICT:-false}"

require_project_root "$PROJECT_DIR"
cd "$PROJECT_DIR"

warnings=0

check_path() {
  local path="$1"
  local label="$2"
  if [[ -e "$path" ]]; then
    echo "[ok]   $label"
  else
    echo "[warn] $label"
    warnings=$((warnings + 1))
  fi
}

check_path "go.mod" "go.mod present"
check_path "cmd" "cmd/ present"
check_path "internal/app" "internal/app composition root present"
check_path "internal/shared" "internal/shared present"
check_path "internal/modules" "internal/modules present"
check_path "migrations" "migrations/ present"
check_path "tests" "tests/ present"
check_path "Dockerfile" "Dockerfile present"
check_path ".github/workflows/ci.yml" "CI workflow present"
check_path "configs/config.example.env" "config example present"

if rg -l 'github.com/labstack/echo/v4' . >/dev/null 2>&1; then
  echo "[ok]   Echo detected"
else
  echo "[warn] Echo not detected"
  warnings=$((warnings + 1))
fi

if [[ -d internal/modules ]]; then
  while IFS= read -r module; do
    module_name="$(basename "$module")"
    check_path "$module/module.go" "$module/module.go present"
    if [[ "$module_name" == "system" ]]; then
      if [[ -d "$module/domain" ]]; then
        echo "[ok]   $module/domain present"
      else
        echo "[ok]   $module/domain optional for technical system module"
      fi
    else
      check_path "$module/domain" "$module/domain present"
    fi
    check_path "$module/application" "$module/application present"
    check_path "$module/infrastructure" "$module/infrastructure present"
    check_path "$module/interfaces/http" "$module/interfaces/http present"
    if find "$module" -name '*_test.go' -type f | grep -q .; then
      echo "[ok]   $module tests present"
    else
      echo "[warn] $module missing tests"
      warnings=$((warnings + 1))
    fi
  done < <(find internal/modules -mindepth 1 -maxdepth 1 -type d | sort)
fi

if rg -n 'internal/modules/.+/infrastructure' internal/modules/*/interfaces/http >/dev/null 2>&1; then
  echo "[warn] interfaces/http imports infrastructure directly"
  warnings=$((warnings + 1))
else
  echo "[ok]   no direct infrastructure imports in interfaces/http"
fi

if rg -n 'database/sql|pgx|redis/go-redis' internal/modules/*/interfaces/http >/dev/null 2>&1; then
  echo "[warn] interfaces/http touches storage packages directly"
  warnings=$((warnings + 1))
else
  echo "[ok]   interfaces/http stays storage free"
fi

if rg -n 'github.com/labstack/echo|database/sql|pgx|redis/go-redis|encoding/json' internal/modules/*/domain >/dev/null 2>&1; then
  echo "[warn] domain layer imports transport or infrastructure packages"
  warnings=$((warnings + 1))
else
  echo "[ok]   domain layer stays transport/infrastructure free"
fi

if rg -n 'github.com/labstack/echo|net/http|database/sql|pgx|redis/go-redis' internal/modules/*/application --glob '!internal/modules/system/**' >/dev/null 2>&1; then
  echo "[warn] application layer imports transport or infrastructure packages"
  warnings=$((warnings + 1))
else
  echo "[ok]   application layer stays transport/infrastructure free"
fi

if rg -n 'go\.uber\.org/dig|github\.com/google/wire|github\.com/facebookgo/inject' . >/dev/null 2>&1; then
  echo "[warn] DI container detected; scaffold expects manual DI"
  warnings=$((warnings + 1))
else
  echo "[ok]   manual DI respected"
fi

if rg -n 'func \(.*\) Validate\(' internal/shared/config >/dev/null 2>&1; then
  echo "[ok]   config validation detected"
else
  echo "[warn] config validation not detected"
  warnings=$((warnings + 1))
fi

if rg -n 'Shutdown\(' internal/app cmd/service >/dev/null 2>&1; then
  echo "[ok]   graceful shutdown detected"
else
  echo "[warn] graceful shutdown not detected"
  warnings=$((warnings + 1))
fi

if rg -n '"/health"|"/ready"|"/version"|"/metrics"' internal/modules >/dev/null 2>&1; then
  echo "[ok]   operational endpoints detected"
else
  echo "[warn] operational endpoints not detected"
  warnings=$((warnings + 1))
fi

echo "warnings: $warnings"
if [[ "$STRICT" == "true" && "$warnings" -gt 0 ]]; then
  exit 1
fi
