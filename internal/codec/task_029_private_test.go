package codec

import (
	"context"
	"errors"
	"testing"
)

func TestTask029CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask029State()
	err := s.Task029Execute(ctx, "batch-029", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-029"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
