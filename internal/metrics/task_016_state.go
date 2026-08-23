package metrics

import "sync"

type Task016State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask016State() *Task016State { return &Task016State{status: map[string]string{}} }
func (s *Task016State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
