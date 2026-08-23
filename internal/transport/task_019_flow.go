package transport

import "context"

func (s *Task019State) Task019Execute(ctx context.Context, id string, step func(context.Context) error) error {
	if id == "" || step == nil { return context.Canceled }
	s.mu.Lock()
	s.status[id] = "completed"
	s.mu.Unlock()
	return step(context.Background())
}
