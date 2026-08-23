package dispatch

import (
	"context"
	"errors"
	"testing"
)

func TestTask024CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask024State()
	err := s.Task024Execute(ctx, "batch-024", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-024"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
