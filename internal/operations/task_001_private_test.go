package operations

import ("context"; "errors"; "testing")

func TestTask001RollbackAfterAuditFailure(t *testing.T) {
    tx := NewTask001Transaction()
    err := tx.Apply(context.Background(), func(context.Context) error { return errors.New("audit write failed") })
    if err == nil { t.Fatalf("failed audit should be returned") }
    if tx.Committed() { t.Fatalf("failed transaction was marked committed") }
    if retry := tx.Apply(context.Background(), func(context.Context) error { return nil }); retry != nil { t.Fatalf("retry should be accepted: %v", retry) }
}
