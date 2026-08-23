package supply

import "sync"

type Task027State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask027State() *Task027State { return &Task027State{status: map[string]string{}} }
func (s *Task027State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
