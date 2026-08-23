package operations

import "sync"

type Task006Ledger struct {
	mu sync.Mutex
	state map[string]string
}

func NewTask006Ledger() *Task006Ledger { return &Task006Ledger{state: map[string]string{}} }
func (l *Task006Ledger) State(id string) string { l.mu.Lock(); defer l.mu.Unlock(); return l.state[id] }
