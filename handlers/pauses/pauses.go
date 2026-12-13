package pauses

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/monitors"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	monitor, err := monitors.TeamMonitor(r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Query[models.Monitor]().
		WhereEq("id", monitor.ID).
		Update(r, db.Values{
			"is_paused":     true,
			"next_check_at": nil,
		})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("monitors.index")
}

func Destroy(r *web.Request) *web.Response {
	monitor, err := monitors.TeamMonitor(r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Query[models.Monitor]().
		WhereEq("id", monitor.ID).
		Update(r, db.Values{
			"is_paused":     false,
			"next_check_at": date.Now(r),
		})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("monitors.index")
}
