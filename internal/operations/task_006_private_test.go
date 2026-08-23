package operations

import (
	"context"
	"errors"
	"testing"
)

func TestTask006FailedPersistenceDoesNotLeaveCompletedLedger(t *testing.T) {
	l := NewTask006Ledger()
	err := l.Complete(context.Background(), "batch-006", func(context.Context) error { return errors.New("disk unavailable") })
	if err == nil { t.Fatal("expected persistence failure") }
	if got := l.State("batch-006"); got != "" { t.Fatalf("failed operation retained state %q", got) }
}
