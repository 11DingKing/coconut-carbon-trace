package request

import "sync"

type Task023State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask023State() *Task023State { return &Task023State{status: map[string]string{}} }
func (s *Task023State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
