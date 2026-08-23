package snapshot

import (
	"context"
	"errors"
	"testing"
)

func TestTask003RestoreStepHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := &Restorer{}
	err := r.StepContext(ctx, "load-coconut-trace", func(got context.Context) error {
		return got.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancelled restore, got %v", err)
	}
	if len(r.Steps()) != 0 {
		t.Fatalf("cancelled restore recorded steps: %v", r.Steps())
	}
}
