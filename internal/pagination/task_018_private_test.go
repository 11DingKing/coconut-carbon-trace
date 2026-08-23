package pagination

import (
	"context"
	"errors"
	"testing"
)

func TestTask018CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask018State()
	err := s.Task018Execute(ctx, "batch-018", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-018"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
