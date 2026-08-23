package codec

import "sync"

type Task029State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask029State() *Task029State { return &Task029State{status: map[string]string{}} }
func (s *Task029State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
