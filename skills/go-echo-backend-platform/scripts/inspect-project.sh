#!/usr/bin/env bash
set -euo pipefail

. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/_common.sh"

PROJECT_DIR="${1:-.}"
require_project_root "$PROJECT_DIR"

cd "$PROJECT_DIR"

echo "project: $(pwd)"
echo "module path: $(module_path_of_project .)"
echo "echo: $( rg -l 'github.com/labstack/echo/v4' . >/dev/null 2>&1 && echo yes || echo no )"
echo "cmd/: $( [[ -d cmd ]] && echo yes || echo no )"
echo "internal/app/: $( [[ -d internal/app ]] && echo yes || echo no )"
echo "internal/shared/: $( [[ -d internal/shared ]] && echo yes || echo no )"
echo "internal/modules/: $( [[ -d internal/modules ]] && echo yes || echo no )"
echo "migrations/: $( [[ -d migrations ]] && echo yes || echo no )"
echo "tests/: $( [[ -d tests ]] && echo yes || echo no )"
echo "Dockerfile: $( [[ -f Dockerfile ]] && echo yes || echo no )"
echo "CI workflow: $( [[ -f .github/workflows/ci.yml ]] && echo yes || echo no )"
echo "config example: $( [[ -f configs/config.example.env ]] && echo yes || echo no )"
echo "config validation: $( rg -n 'func \(.*\) Validate\(' internal/shared/config >/dev/null 2>&1 && echo yes || echo no )"
echo "graceful shutdown: $( rg -n 'Shutdown\(' internal/app cmd/service >/dev/null 2>&1 && echo yes || echo no )"
echo "metrics endpoint: $( rg -n '"/metrics"' internal/modules >/dev/null 2>&1 && echo yes || echo no )"
echo "health service: $( [[ -d internal/shared/health ]] && echo yes || echo no )"
echo "auth hooks: $( [[ -d internal/shared/auth ]] && echo yes || echo no )"
echo "postgres wrapper: $( rg -n 'internal/shared/postgres' . >/dev/null 2>&1 && echo yes || echo no )"
echo "postgres tx helper: $( [[ -f internal/shared/postgres/tx.go ]] && echo yes || echo no )"
echo "redis wrapper: $( rg -n 'internal/shared/redis' . >/dev/null 2>&1 && echo yes || echo no )"
echo "outbox primitives: $( [[ -d internal/shared/outbox ]] && echo yes || echo no )"
echo "manual DI only: $( rg -n 'go\.uber\.org/dig|github\.com/google/wire|github\.com/facebookgo/inject' . >/dev/null 2>&1 && echo no || echo yes )"

if [[ -d internal/modules ]]; then
  echo "modules:"
  while IFS= read -r module; do
    printf '  - %s\n' "$module"
    for layer in domain application infrastructure interfaces/http; do
      if [[ -d "$module/$layer" ]]; then
        printf '      %s: yes\n' "$layer"
      else
        printf '      %s: no\n' "$layer"
      fi
    done
    if find "$module" -name '*_test.go' -type f | grep -q .; then
      printf '      tests: yes\n'
    else
      printf '      tests: no\n'
    fi
    if rg -n 'type [A-Z][A-Za-z0-9]*Worker struct|New[A-Z][A-Za-z0-9]*Worker|Run[A-Z][A-Za-z0-9_]*\(' "$module/application" "$module/infrastructure" >/dev/null 2>&1; then
      printf '      workers: yes\n'
    else
      printf '      workers: no\n'
    fi
  done < <(find internal/modules -mindepth 1 -maxdepth 1 -type d | sort)
fi
