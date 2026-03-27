#!/usr/bin/env bash

set -euo pipefail

fail() {
  echo "$*" >&2
  exit 1
}

require_project_root() {
  local project_dir="$1"
  [[ -d "$project_dir" ]] || fail "project directory not found: $project_dir"
  [[ -f "$project_dir/go.mod" ]] || fail "go.mod not found in: $project_dir"
}

normalize_package_name() {
  printf '%s\n' "$1" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+//g'
}

normalize_file_name() {
  printf '%s\n' "$1" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/_/g; s/^_+//; s/_+$//'
}

normalize_route_segment() {
  printf '%s\n' "$1" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//'
}

to_pascal_case() {
  printf '%s\n' "$1" | sed -E 's/[^A-Za-z0-9]+/ /g' | awk '{
    for (i = 1; i <= NF; i++) {
      printf toupper(substr($i, 1, 1)) tolower(substr($i, 2))
    }
    printf "\n"
  }'
}

module_path_of_project() {
  local project_dir="$1"
  awk '/^module /{print $2; exit}' "$project_dir/go.mod"
}

assert_contains_marker() {
  local file="$1"
  local marker="$2"
  grep -Fq "$marker" "$file" || fail "marker '$marker' not found in $file"
}

insert_block_before_marker() {
  local file="$1"
  local marker="$2"
  local block="$3"

  python3 - "$file" "$marker" "$block" <<'PY'
import pathlib
import sys

path = pathlib.Path(sys.argv[1])
marker = sys.argv[2]
block = sys.argv[3]
content = path.read_text()

if block in content:
    sys.exit(0)
if marker not in content:
    raise SystemExit(f"marker not found: {marker}")

path.write_text(content.replace(marker, block + "\n" + marker, 1))
PY
}

gofmt_project() {
  local project_dir="$1"
  if command -v gofmt >/dev/null 2>&1; then
    (
      cd "$project_dir"
      mapfile -t go_files < <(find . -name '*.go' -type f | sort)
      if [[ "${#go_files[@]}" -gt 0 ]]; then
        gofmt -w "${go_files[@]}"
      fi
    )
  fi
}

go_run_project() {
  local project_dir="$1"
  shift

  (
    cd "$project_dir"
    mkdir -p .cache/go-build
    mkdir -p .cache/go-tmp
    env GOCACHE="$(pwd)/.cache/go-build" GOTMPDIR="$(pwd)/.cache/go-tmp" "$@"
  )
}

tidy_project() {
  local project_dir="$1"
  if command -v go >/dev/null 2>&1; then
    go_run_project "$project_dir" go mod tidy
  fi
}

test_project() {
  local project_dir="$1"
  if command -v go >/dev/null 2>&1; then
    go_run_project "$project_dir" go test ./... -count=1 -timeout 30s
  fi
}
