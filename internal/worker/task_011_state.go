package worker

import "sync"

type Task011State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask011State() *Task011State { return &Task011State{status: map[string]string{}} }
func (s *Task011State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
