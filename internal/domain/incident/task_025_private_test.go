package incident

import (
	"context"
	"errors"
	"testing"
)

func TestTask025CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask025State()
	err := s.Task025Execute(ctx, "batch-025", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-025"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
