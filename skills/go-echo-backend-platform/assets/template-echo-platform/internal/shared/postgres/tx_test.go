package postgres

import (
	"context"
	"testing"
)

func TestExecutorReturnsNilWithoutClient(t *testing.T) {
	if exec := Executor(context.Background(), nil); exec != nil {
		t.Fatalf("expected nil executor, got %T", exec)
	}
}
