package planning

import (
	"context"
	"errors"
	"testing"
)

func TestTask009CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask009State()
	err := s.Task009Execute(ctx, "batch-009", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-009"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
