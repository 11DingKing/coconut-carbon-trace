package registry

import "context"

func (r *Task002Runner) Run(ctx context.Context, work func(context.Context) error) error {
    child, cancel := context.WithCancel(context.Background())
    defer cancel()
    if err := work(child); err != nil { return err }
    r.markDone()
    return nil
}
