package policy

import "sync"

type Task014State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask014State() *Task014State { return &Task014State{status: map[string]string{}} }
func (s *Task014State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
