package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
	"app/jobs"
	"app/services"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()

	s.Call("heartbeat-scheduler", func(ctx context.Context) error {
		actions.PingHeartbeat(ctx, services.From(ctx).Healthchecks.SchedulerPingURL)

		return nil
	}).EveryMinute()

	s.Job(jobs.PingQueueHeartbeat{}).EveryMinute()
}
