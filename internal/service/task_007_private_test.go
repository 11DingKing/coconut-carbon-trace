package service

import (
	"context"
	"errors"
	"testing"
)

func TestTask007ServiceCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := NewTask007State()
	err := s.Task007Execute(ctx, "batch-007", func(got context.Context) error { return got.Err() })
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if got := s.Status("batch-007"); got != "" { t.Fatalf("cancelled operation retained status %q", got) }
}
