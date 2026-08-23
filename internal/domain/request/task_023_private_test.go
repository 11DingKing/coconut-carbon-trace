package request

import (
	"context"
	"errors"
	"testing"
)

func TestTask023CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask023State()
	err := s.Task023Execute(ctx, "batch-023", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-023"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
