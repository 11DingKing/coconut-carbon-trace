package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTask002CancellationStopsRetryDelay(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	p := Policy{Max: 3, Base: time.Millisecond, Cap: time.Millisecond}
	err := p.Run(ctx, func(context.Context, int) error {
		calls++
		if calls == 1 {
			cancel()
			return errors.New("transient failure")
		}
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("retry continued after cancellation: %d calls", calls)
	}
}
