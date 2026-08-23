package retry

import "sync"

type Task021State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask021State() *Task021State { return &Task021State{status: map[string]string{}} }
func (s *Task021State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
