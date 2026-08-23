package policy

import (
	"context"
	"errors"
	"testing"
)

func TestTask014CancellationBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask014State()
	err := s.Task014Execute(ctx, "batch-014", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-014"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
