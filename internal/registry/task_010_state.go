package registry

import "sync"

type Task010State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask010State() *Task010State { return &Task010State{status: map[string]string{}} }
func (s *Task010State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
