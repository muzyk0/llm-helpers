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
MODULE_PATH="$(module_path_of_project "$PROJECT_DIR")"
PKG_NAME="$(normalize_package_name "$MODULE_NAME")"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
TEMPLATE_DIR="$SKILL_DIR/assets/template-echo-platform"

[[ -d "$MODULE_DIR" ]] || fail "module not found: $MODULE_DIR"
[[ -d "$PROJECT_DIR/internal/shared/postgres" ]] || fail "shared postgres wrapper not found"
[[ -d "$PROJECT_DIR/internal/shared/redis" ]] || fail "shared redis wrapper not found"

mkdir -p "$PROJECT_DIR/internal/shared/outbox"

copy_template_file_if_missing() {
  local source="$1"
  local target="$2"

  if [[ ! -f "$target" ]]; then
    cp "$source" "$target"
    sed -i "s|example.com/yourorg/yourservice|$MODULE_PATH|g" "$target"
  fi
}

copy_template_file_if_missing \
  "$TEMPLATE_DIR/internal/shared/postgres/tx.go" \
  "$PROJECT_DIR/internal/shared/postgres/tx.go"
copy_template_file_if_missing \
  "$TEMPLATE_DIR/internal/shared/outbox/outbox.go" \
  "$PROJECT_DIR/internal/shared/outbox/outbox.go"
copy_template_file_if_missing \
  "$TEMPLATE_DIR/internal/shared/outbox/postgres.go" \
  "$PROJECT_DIR/internal/shared/outbox/postgres.go"

cat > "$MODULE_DIR/application/storage.go" <<EOF
package application

import "context"

type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type EventRecorder interface {
	RecordEvent(ctx context.Context, topic, key string, payload []byte, metadata map[string]string) error
}
EOF

cat > "$MODULE_DIR/infrastructure/postgres_store.go" <<EOF
package infrastructure

import (
	"context"
	"fmt"

	"$MODULE_PATH/internal/shared/postgres"
)

type PostgresStore struct {
	client *postgres.Client
}

func NewPostgresStore(client *postgres.Client) *PostgresStore {
	return &PostgresStore{client: client}
}

func (s *PostgresStore) Enabled() bool {
	return s.client != nil && s.client.Enabled()
}

func (s *PostgresStore) Executor(ctx context.Context) (postgres.DBTX, error) {
	exec := postgres.Executor(ctx, s.client)
	if exec == nil {
		return nil, fmt.Errorf("postgres executor unavailable for module $PKG_NAME")
	}
	return exec, nil
}
EOF

cat > "$MODULE_DIR/infrastructure/redis_cache.go" <<EOF
package infrastructure

import (
	"strings"

	"$MODULE_PATH/internal/shared/redis"
)

type RedisCache struct {
	client *redis.Client
	prefix string
}

func NewRedisCache(prefix string, client *redis.Client) *RedisCache {
	if prefix == "" {
		prefix = "$MODULE_NAME"
	}
	return &RedisCache{
		client: client,
		prefix: prefix,
	}
}

func (c *RedisCache) Enabled() bool {
	return c.client != nil && c.client.Enabled()
}

func (c *RedisCache) Key(parts ...string) string {
	filtered := make([]string, 0, len(parts)+1)
	filtered = append(filtered, c.prefix)
	for _, part := range parts {
		if part != "" {
			filtered = append(filtered, part)
		}
	}
	return strings.Join(filtered, ":")
}

func (c *RedisCache) Client() *redis.Client {
	return c.client
}
EOF

cat > "$MODULE_DIR/infrastructure/outbox.go" <<EOF
package infrastructure

import (
	"context"

	"$MODULE_PATH/internal/shared/outbox"
	"$MODULE_PATH/internal/shared/postgres"
)

type EventRecorder struct {
	module string
	client *postgres.Client
	writer outbox.PostgresWriter
}

func NewEventRecorder(module string, client *postgres.Client) *EventRecorder {
	if module == "" {
		module = "$MODULE_NAME"
	}
	return &EventRecorder{
		module: module,
		client: client,
		writer: outbox.NewPostgresWriter("outbox_messages"),
	}
}

func (r *EventRecorder) RecordEvent(ctx context.Context, topic, key string, payload []byte, metadata map[string]string) error {
	if metadata == nil {
		metadata = map[string]string{}
	}
	metadata["module"] = r.module

	return r.writer.Record(ctx, postgres.Executor(ctx, r.client), outbox.Message{
		Topic:    topic,
		Key:      key,
		Payload:  payload,
		Metadata: metadata,
	})
}
EOF

gofmt_project "$PROJECT_DIR"
test_project "$PROJECT_DIR"

cat <<EOF
storage scaffold created for module $MODULE_NAME

next steps:
  - replace placeholder repository methods with explicit SQL and cache operations
  - call application.Transactor from write use cases that need transactional consistency
  - record integration events through the generated EventRecorder instead of publishing inline
EOF
