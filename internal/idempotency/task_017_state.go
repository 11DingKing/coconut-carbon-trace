package idempotency

import "sync"

type Task017State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask017State() *Task017State { return &Task017State{status: map[string]string{}} }
func (s *Task017State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
