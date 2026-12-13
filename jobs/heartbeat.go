package jobs

import (
	"context"

	"app/actions"
	"app/services"
)

// PingQueueHeartbeat proves the queue pipeline works end to end: the
// scheduler dispatches it every minute and it only pings once a worker
// actually processes it.
type PingQueueHeartbeat struct{}

func (j PingQueueHeartbeat) Handle(ctx context.Context) error {
	actions.PingHeartbeat(ctx, services.From(ctx).Healthchecks.QueuePingURL)

	return nil
}
