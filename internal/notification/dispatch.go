package notification

import (
	"context"
	"github.com/11DingKing/coconut-carbon-trace/internal/retry"
)

func sendWithRetry(ctx context.Context, sink Sink, msg Message, policy retry.Policy) error {
	return policy.Run(ctx, func(attemptCtx context.Context, _ int) error {
		return sink.Send(attemptCtx, msg)
	})
}
