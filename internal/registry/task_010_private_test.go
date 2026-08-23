package registry

import (
	"context"
	"errors"
	"testing"
)

func TestTask010CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask010State()
	err := s.Task010Execute(ctx, "batch-010", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-010"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
