#!/usr/bin/env bash
set -euo pipefail

. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/_common.sh"

if [[ $# -lt 3 ]]; then
  echo "usage: $0 <project-dir> <module-name> <worker-name>" >&2
  exit 1
fi

PROJECT_DIR="$1"
MODULE_NAME="$2"
WORKER_NAME="$3"
require_project_root "$PROJECT_DIR"

MODULE_DIR="$PROJECT_DIR/internal/modules/$MODULE_NAME"
MODULE_FILE="$MODULE_DIR/module.go"
FILE_NAME="$(normalize_file_name "$WORKER_NAME")"
TYPE_NAME="$(to_pascal_case "$WORKER_NAME")"

[[ -d "$MODULE_DIR" ]] || fail "module not found: $MODULE_DIR"
[[ -f "$MODULE_FILE" ]] || fail "module file not found: $MODULE_FILE"
assert_contains_marker "$MODULE_FILE" "// go-echo-backend-platform:workers"

cat > "$MODULE_DIR/application/${FILE_NAME}_job.go" <<EOF
package application

import "context"

func (s *Service) Run${TYPE_NAME}(_ context.Context) error {
	return nil
}
EOF

cat > "$MODULE_DIR/infrastructure/${FILE_NAME}_worker.go" <<EOF
package infrastructure

import (
	"context"
	"errors"
	"log/slog"
)

type ${TYPE_NAME}Runner interface {
	Run${TYPE_NAME}(ctx context.Context) error
}

type ${TYPE_NAME}Worker struct {
	runner ${TYPE_NAME}Runner
	logger *slog.Logger
	cancel context.CancelFunc
	done   chan struct{}
}

func New${TYPE_NAME}Worker(runner ${TYPE_NAME}Runner, logger *slog.Logger) *${TYPE_NAME}Worker {
	return &${TYPE_NAME}Worker{
		runner: runner,
		logger: logger,
	}
}

func (w *${TYPE_NAME}Worker) Start(ctx context.Context) error {
	if w.done != nil {
		return nil
	}

	runCtx, cancel := context.WithCancel(ctx)
	w.cancel = cancel
	w.done = make(chan struct{})

	go func() {
		defer close(w.done)
		if err := w.runner.Run${TYPE_NAME}(runCtx); err != nil && !errors.Is(err, context.Canceled) {
			w.logger.Error("worker exited with error", "worker", "$FILE_NAME", "error", err)
		}
	}()

	return nil
}

func (w *${TYPE_NAME}Worker) Close(ctx context.Context) error {
	if w.cancel != nil {
		w.cancel()
	}
	if w.done == nil {
		return nil
	}

	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
EOF

read -r -d '' worker_block <<EOF || true
		infrastructure.New${TYPE_NAME}Worker(service, deps.Logger),
EOF

insert_block_before_marker "$MODULE_FILE" "// go-echo-backend-platform:workers" "$worker_block"

gofmt_project "$PROJECT_DIR"
test_project "$PROJECT_DIR"

cat <<EOF
worker scaffold created for $MODULE_NAME/$WORKER_NAME

next steps:
  - move scheduling, retry, and idempotency policy into the worker instead of the application service
  - add module-specific tests for failure and shutdown behavior if this worker becomes long-lived
EOF
