package httpapi

import "sync"

type Task028State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask028State() *Task028State { return &Task028State{status: map[string]string{}} }
func (s *Task028State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
