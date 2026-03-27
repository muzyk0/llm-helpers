package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"example.com/yourorg/yourservice/internal/shared/postgres"
)

type PostgresWriter struct {
	table string
}

func NewPostgresWriter(table string) PostgresWriter {
	if table == "" {
		table = "outbox_messages"
	}
	return PostgresWriter{table: table}
}

func (w PostgresWriter) Record(ctx context.Context, exec postgres.DBTX, msg Message) error {
	if exec == nil {
		return postgres.ErrNotStarted
	}

	prepared, err := Prepare(msg)
	if err != nil {
		return err
	}

	metadataJSON, err := json.Marshal(prepared.Metadata)
	if err != nil {
		return fmt.Errorf("marshal outbox metadata: %w", err)
	}

	if _, err := exec.Exec(ctx,
		fmt.Sprintf(
			"insert into %s (id, topic, key, payload, metadata, created_at) values ($1, $2, $3, $4, $5, $6)",
			w.table,
		),
		prepared.ID,
		prepared.Topic,
		prepared.Key,
		prepared.Payload,
		metadataJSON,
		prepared.CreatedAt,
	); err != nil {
		return fmt.Errorf("insert outbox message: %w", err)
	}

	return nil
}
