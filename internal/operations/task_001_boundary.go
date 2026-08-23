package operations

import ("errors"; "sync")

var ErrTask001Committed = errors.New("task001 already committed")

type Task001Transaction struct {
    mu sync.Mutex
    committed bool
}
func NewTask001Transaction() *Task001Transaction { return &Task001Transaction{} }
func (t *Task001Transaction) Committed() bool { t.mu.Lock(); defer t.mu.Unlock(); return t.committed }
