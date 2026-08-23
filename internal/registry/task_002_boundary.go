package registry

import "sync"

type Task002Runner struct {
    mu sync.Mutex
    completed bool
}
func NewTask002Runner() *Task002Runner { return &Task002Runner{} }
func (r *Task002Runner) Completed() bool { r.mu.Lock(); defer r.mu.Unlock(); return r.completed }
func (r *Task002Runner) markDone() { r.mu.Lock(); r.completed=true; r.mu.Unlock() }
