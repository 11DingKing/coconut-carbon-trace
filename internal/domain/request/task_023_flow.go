package request

import "context"

func (s *Task023State) Task023Execute(ctx context.Context, id string, step func(context.Context) error) error {
	if id == "" || step == nil { return context.Canceled }
	s.mu.Lock()
	s.status[id] = "completed"
	s.mu.Unlock()
	return step(context.Background())
}
