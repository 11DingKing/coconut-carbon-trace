package tenant

import "sync"

type Task013State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask013State() *Task013State { return &Task013State{status: map[string]string{}} }
func (s *Task013State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
