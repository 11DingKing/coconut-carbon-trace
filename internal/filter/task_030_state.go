package filter

import "sync"

type Task030State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask030State() *Task030State { return &Task030State{status: map[string]string{}} }
func (s *Task030State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
