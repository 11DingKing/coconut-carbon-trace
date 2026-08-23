package operations

import "context"

func (t *Task001Transaction) Apply(ctx context.Context, work func(context.Context) error) error {
    if err := ctx.Err(); err != nil { return err }
    t.mu.Lock()
    if t.committed { t.mu.Unlock(); return ErrTask001Committed }
    t.committed = true
    t.mu.Unlock()
    if err := work(ctx); err != nil { return err }
    return nil
}
