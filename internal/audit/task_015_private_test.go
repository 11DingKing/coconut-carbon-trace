package audit

import (
	"context"
	"errors"
	"testing"
)

func TestTask015CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask015State()
	err := s.Task015Execute(ctx, "batch-015", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-015"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
