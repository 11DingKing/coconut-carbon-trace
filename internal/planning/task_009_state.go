package planning

import "sync"

type Task009State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask009State() *Task009State { return &Task009State{status: map[string]string{}} }
func (s *Task009State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
