package dispatch

import "sync"

type Task024State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask024State() *Task024State { return &Task024State{status: map[string]string{}} }
func (s *Task024State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
