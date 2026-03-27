package outbox

import "testing"

func TestPrepareFillsDefaults(t *testing.T) {
	msg, err := Prepare(Message{Topic: "widget.created"})
	if err != nil {
		t.Fatalf("prepare message: %v", err)
	}
	if msg.ID == "" {
		t.Fatal("expected generated id")
	}
	if msg.CreatedAt.IsZero() {
		t.Fatal("expected created_at")
	}
}
