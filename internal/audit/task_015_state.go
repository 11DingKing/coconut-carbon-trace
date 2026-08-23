package audit

import "sync"

type Task015State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask015State() *Task015State { return &Task015State{status: map[string]string{}} }
func (s *Task015State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
