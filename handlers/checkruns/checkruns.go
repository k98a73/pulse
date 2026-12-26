package checkruns

import (
	"go.laravel.com/web"

	"app/actions"
	"app/checks"
	"app/services"
)

// Store runs the monitors that are due and pings the scheduler heartbeat only
// when the sweep succeeds, so a failing sweep goes silent on Healthchecks too.
func Store(r *web.Request) *web.Response {
	if err := checks.RunDueChecks(r); err != nil {
		return web.Fail(err)
	}

	actions.PingHeartbeat(r, services.From(r).Healthchecks.SchedulerPingURL)

	return web.NoContent()
}
