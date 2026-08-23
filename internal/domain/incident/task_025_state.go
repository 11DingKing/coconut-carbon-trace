package incident

import "sync"

type Task025State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask025State() *Task025State { return &Task025State{status: map[string]string{}} }
func (s *Task025State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
