package format

import (
	"context"
	"errors"
	"testing"
)

func TestTask012CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask012State()
	err := s.Task012Execute(ctx, "batch-012", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-012"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
