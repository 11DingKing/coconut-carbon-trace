package clock

import "sync"

type Task020State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask020State() *Task020State { return &Task020State{status: map[string]string{}} }
func (s *Task020State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
