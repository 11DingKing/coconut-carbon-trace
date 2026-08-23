package tenant

import (
	"context"
	"errors"
	"testing"
)

func TestTask013CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask013State()
	err := s.Task013Execute(ctx, "batch-013", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-013"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
