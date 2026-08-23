package sqlite

import "sync"

type Task022State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask022State() *Task022State { return &Task022State{status: map[string]string{}} }
func (s *Task022State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
