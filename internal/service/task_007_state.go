package service

import "sync"

type Task007State struct {
	mu sync.Mutex
	status map[string]string
}

func NewTask007State() *Task007State { return &Task007State{status: map[string]string{}} }
func (s *Task007State) Status(id string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.status[id] }
