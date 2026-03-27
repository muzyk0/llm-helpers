#!/usr/bin/env bash
set -euo pipefail

. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/_common.sh"

if [[ $# -lt 2 ]]; then
  echo "usage: $0 <target-dir> <go-module-path> [service-name]" >&2
  exit 1
fi

TARGET_DIR="$1"
GO_MODULE_PATH="$2"
SERVICE_NAME="${3:-$(basename "$TARGET_DIR")}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
TEMPLATE_DIR="$SKILL_DIR/assets/template-echo-platform"

[[ -d "$TEMPLATE_DIR" ]] || fail "template directory not found: $TEMPLATE_DIR"

if [[ ! "$GO_MODULE_PATH" =~ ^[[:alnum:]_.-]+(/[[:alnum:]_.-]+)+$ ]]; then
  fail "go module path looks invalid: $GO_MODULE_PATH"
fi

if [[ -e "$TARGET_DIR" ]] && [[ -n "$(find "$TARGET_DIR" -mindepth 1 -maxdepth 1 2>/dev/null)" ]]; then
  fail "target directory must be empty: $TARGET_DIR"
fi

mkdir -p "$TARGET_DIR"
cp -R "$TEMPLATE_DIR"/. "$TARGET_DIR"

find "$TARGET_DIR" -type f | while read -r file; do
  case "$file" in
    *.go|*.mod|*.sum|*.md|*.yaml|*.yml|*.sql|*.env|*/Dockerfile|*/Makefile)
      sed -i \
        -e "s|example.com/yourorg/yourservice|$GO_MODULE_PATH|g" \
        -e "s|template-service|$SERVICE_NAME|g" \
        "$file"
      ;;
  esac
done

gofmt_project "$TARGET_DIR"
tidy_project "$TARGET_DIR"
test_project "$TARGET_DIR"

cat <<EOF
initialized Echo backend platform scaffold at $TARGET_DIR

next steps:
  1. review configs/config.example.env
  2. replace the example bounded context with real modules
  3. wire storage repositories and migrations for your domain
EOF
