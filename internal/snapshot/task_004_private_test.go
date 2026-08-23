package snapshot

import (
	"context"
	"errors"
	"testing"
)

type task004Recovery struct { calls int }
func (r *task004Recovery) Recover(ctx context.Context) error { r.calls++; return ctx.Err() }

func TestTask004RecoveryManagerStopsCancelledRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	item := &task004Recovery{}
	m := &Manager{}
	m.Add(item)
	errs := m.Run(ctx)
	if len(errs) != 1 || !errors.Is(errs[0], context.Canceled) {
		t.Fatalf("expected one cancellation error, got %v", errs)
	}
	if item.calls != 0 {
		t.Fatalf("cancelled recovery was invoked %d times", item.calls)
	}
}
