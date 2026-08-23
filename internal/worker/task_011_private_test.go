package worker

import (
	"context"
	"errors"
	"testing"
)

func TestTask011CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask011State()
	err := s.Task011Execute(ctx, "batch-011", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-011"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
