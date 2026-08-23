package format

import "sync"

type Task012State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask012State() *Task012State { return &Task012State{status: map[string]string{}} }
func (s *Task012State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
