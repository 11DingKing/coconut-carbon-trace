package transport

import (
	"context"
	"errors"
	"testing"
)

func TestTask019CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask019State()
	err := s.Task019Execute(ctx, "batch-019", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-019"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
