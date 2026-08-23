package notification

import (
	"context"
	"errors"
	"testing"
	"time"
	"github.com/11DingKing/coconut-carbon-trace/internal/retry"
)

func TestTask005CancelledNotificationDoesNotSend(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	sink := &MemorySink{}
	svc := Service{Sink: sink}
	err := svc.NotifyWithRetry(ctx, retry.Policy{Max: 2, Base: time.Millisecond, Cap: time.Millisecond}, "ops", "cancelled", "batch")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if got := sink.Snapshot(); len(got) != 0 {
		t.Fatalf("cancelled notification was delivered: %v", got)
	}
}
