package filter

import (
	"context"
	"errors"
	"testing"
)

func TestTask030CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask030State()
	err := s.Task030Execute(ctx, "batch-030", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-030"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
