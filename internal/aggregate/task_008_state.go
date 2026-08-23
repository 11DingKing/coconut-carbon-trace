package aggregate

import "sync"

type Task008State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask008State() *Task008State { return &Task008State{status: map[string]string{}} }
func (s *Task008State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
