package plan

import "sync"

type Task026State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask026State() *Task026State { return &Task026State{status: map[string]string{}} }
func (s *Task026State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
