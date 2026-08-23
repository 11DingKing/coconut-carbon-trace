package operations

import (
	"context"
	"errors"
)

func (l *Task006Ledger) Complete(ctx context.Context, id string, persist func(context.Context) error) error {
	if id == "" || persist == nil { return errors.New("invalid operation") }
	l.mu.Lock()
	l.state[id] = "completed"
	l.mu.Unlock()
	if err := persist(ctx); err != nil { return err }
	return nil
}
