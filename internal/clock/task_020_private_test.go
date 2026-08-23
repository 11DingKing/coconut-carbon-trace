package clock

import (
	"context"
	"errors"
	"testing"
)

func TestTask020CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask020State()
	err := s.Task020Execute(ctx, "batch-020", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-020"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
