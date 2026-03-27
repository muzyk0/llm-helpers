package outbox

import (
	"context"
	"errors"
	"strconv"
	"time"
)

var ErrTopicRequired = errors.New("outbox topic is required")

type Message struct {
	ID        string            `json:"id"`
	Topic     string            `json:"topic"`
	Key       string            `json:"key,omitempty"`
	Payload   []byte            `json:"payload"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

type Recorder interface {
	Record(ctx context.Context, msg Message) error
}

type NopRecorder struct{}

func (NopRecorder) Record(_ context.Context, _ Message) error { return nil }

func Prepare(msg Message) (Message, error) {
	if msg.Topic == "" {
		return Message{}, ErrTopicRequired
	}
	if msg.ID == "" {
		msg.ID = strconv.FormatInt(time.Now().UTC().UnixNano(), 10)
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now().UTC()
	}
	return msg, nil
}
