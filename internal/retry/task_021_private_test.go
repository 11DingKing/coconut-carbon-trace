package retry

import (
	"context"
	"errors"
	"testing"
)

func TestTask021CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask021State()
	err := s.Task021Execute(ctx, "batch-021", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-021"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
