package transport

import "sync"

type Task019State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask019State() *Task019State { return &Task019State{status: map[string]string{}} }
func (s *Task019State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
