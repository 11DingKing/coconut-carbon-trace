package registry

import ("context"; "testing")

func TestTask002CancellationReachesProcess(t *testing.T) {
    ctx, cancel := context.WithCancel(context.Background())
    cancel()
    r := NewTask002Runner()
    err := r.Run(ctx, func(got context.Context) error { return got.Err() })
    if err == nil { t.Fatalf("cancelled process was allowed to continue") }
    if r.Completed() { t.Fatalf("cancelled process was recorded as completed") }
}
