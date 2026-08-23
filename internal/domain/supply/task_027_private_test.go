package supply

import (
	"context"
	"errors"
	"testing"
)

func TestTask027CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask027State()
	err := s.Task027Execute(ctx, "batch-027", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-027"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
