package aggregate

import (
	"context"
	"errors"
	"testing"
)

func TestTask008CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask008State()
	err := s.Task008Execute(ctx, "batch-008", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-008"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
