package pauses

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/monitors"
)

func Store(r *web.Request) *web.Response {
	monitor, err := monitors.TeamMonitor(r)
	if err != nil {
		return web.Fail(err)
	}

	monitor.IsPaused = true
	monitor.NextCheckAt = nil

	if err := model.Save(r, &monitor); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("monitors.index")
}

func Destroy(r *web.Request) *web.Response {
	monitor, err := monitors.TeamMonitor(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	monitor.IsPaused = false
	monitor.NextCheckAt = &now

	if err := model.Save(r, &monitor); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("monitors.index")
}
