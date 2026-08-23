package httpapi

import (
	"context"
	"errors"
	"testing"
)

func TestTask028CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask028State()
	err := s.Task028Execute(ctx, "batch-028", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-028"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
