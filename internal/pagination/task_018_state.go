package pagination

import "sync"

type Task018State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask018State() *Task018State { return &Task018State{status: map[string]string{}} }
func (s *Task018State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
