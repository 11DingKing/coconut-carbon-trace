package plan

import (
	"context"
	"errors"
	"testing"
)

func TestTask026CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask026State()
	err := s.Task026Execute(ctx, "batch-026", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-026"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
