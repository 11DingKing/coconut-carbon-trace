package metrics

import (
	"context"
	"errors"
	"testing"
)

func TestTask016CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask016State()
	err := s.Task016Execute(ctx, "batch-016", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-016"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
