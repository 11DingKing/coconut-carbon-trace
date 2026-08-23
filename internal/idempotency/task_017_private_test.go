package idempotency

import (
	"context"
	"errors"
	"testing"
)

func TestTask017CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask017State()
	err := s.Task017Execute(ctx, "batch-017", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-017"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
