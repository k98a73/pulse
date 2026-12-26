package monitors

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/rules"
)

type MonitorForm struct {
	Type            string  `json:"type"`
	Name            string  `json:"name"`
	Target          string  `json:"target"`
	IntervalSeconds int64   `json:"interval_seconds"`
	TimeoutSeconds  int64   `json:"timeout_seconds"`
	ExpectedStatus  int64   `json:"expected_status"`
	Keyword         *string `json:"keyword"`
}

// Keywords only apply to http checks, so a tcp monitor never keeps one.
func (f *MonitorForm) storedKeyword() *string {
	if f.Type != models.MonitorTypeHTTP {
		return nil
	}

	return f.Keyword
}

func (f *MonitorForm) Rules() validation.Rules {
	isHTTP := f.Type == models.MonitorTypeHTTP
	isTCP := f.Type == models.MonitorTypeTCP

	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.MonitorTypeHTTP, models.MonitorTypeTCP)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Target,
			rule.Required,
			rule.Max(models.MaxTargetLength),
			rule.When(isHTTP, rule.URL, rules.PublicURL{}),
			rule.When(isTCP, rules.PublicHostPort{}),
		),
		rule.Field(&f.IntervalSeconds, rule.Required, rule.Min(30), rule.Max(models.MaxIntervalSeconds)),
		rule.Field(&f.TimeoutSeconds, rule.Required, rule.Min(1), rule.Max(min(f.IntervalSeconds, models.MaxTimeoutSeconds))),
		rule.Field(&f.ExpectedStatus, rule.When(isHTTP, rule.Required, rule.Between(100, 599))),
		rule.Field(&f.Keyword, rule.When(isHTTP, rule.Max(255))),
	)
}

// MonitorRow is a monitor with the result of its latest check. LastCheckOK is nil until the monitor has been checked.
type MonitorRow struct {
	models.Monitor
	LastCheckOK *bool `json:"last_check_ok"`
}

func Index(r *web.Request) *web.Response {
	teamID := models.CurrentUser(r).TeamID

	return inertia.Render("Monitors/Index", inertia.Props{
		"monitors": inertia.Lazy(func(ctx context.Context) ([]MonitorRow, error) {
			monitors, err := model.Query[models.Monitor]().
				WhereEq("team_id", teamID).
				Latest("id").
				Get(ctx)
			if err != nil {
				return nil, err
			}

			rows := make([]MonitorRow, 0, len(monitors))
			for _, monitor := range monitors {
				row := MonitorRow{Monitor: monitor}
				latest, err := model.Query[models.Check]().
					WhereEq("monitor_id", monitor.ID).
					Latest("checked_at").
					OrderByDesc("id").
					First(ctx)
				var notFound *db.NotFoundError
				switch {
				case errors.As(err, &notFound):
				case err != nil:
					return nil, err
				default:
					row.LastCheckOK = &latest.Ok
				}
				rows = append(rows, row)
			}

			return rows, nil
		}).LiveOn(teamChannel(teamID), events.MonitorChecked{}),
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Monitors/Create")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MonitorForm]()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	monitor := models.Monitor{
		TeamID:          models.CurrentUser(r).TeamID,
		Name:            form.Name,
		Type:            form.Type,
		Target:          form.Target,
		IntervalSeconds: form.IntervalSeconds,
		TimeoutSeconds:  form.TimeoutSeconds,
		ExpectedStatus:  form.ExpectedStatus,
		Keyword:         form.storedKeyword(),
		NextCheckAt:     &now,
	}
	if err := createWithinTeamLimit(r, &monitor); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("monitors.show", "monitor", &monitor)
}

// The check engine shares its workers across teams, so one team's count is bounded.
func createWithinTeamLimit(ctx context.Context, monitor *models.Monitor) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Concurrent creates would otherwise all pass the count.
		if _, err := model.Query[models.Team]().WhereEq("id", monitor.TeamID).LockForUpdate().First(ctx); err != nil {
			return err
		}

		count, err := model.Query[models.Monitor]().WhereEq("team_id", monitor.TeamID).Count(ctx)
		if err != nil {
			return err
		}
		if count >= models.MaxMonitorsPerTeam {
			var invalid validation.Errors
			invalid.Add("monitors", fmt.Sprintf("Your team already has the maximum of %d monitors.", models.MaxMonitorsPerTeam))

			return &web.InputError{Fields: invalid}
		}

		return model.Create(ctx, monitor)
	})
}

func Show(r *web.Request) *web.Response {
	monitor, err := TeamMonitor(r)
	if err != nil {
		return web.Fail(err)
	}

	teamID := monitor.TeamID

	return inertia.Render("Monitors/Show", inertia.Props{
		"monitor": inertia.Lazy(func(context.Context) (models.Monitor, error) {
			return TeamMonitor(r)
		}).LiveOn(teamChannel(teamID), events.MonitorChecked{}),
		"checks": inertia.Lazy(func(ctx context.Context) ([]models.Check, error) {
			return model.Query[models.Check]().
				WhereEq("monitor_id", monitor.ID).
				Latest("checked_at").
				OrderByDesc("id").
				Limit(10).
				Get(ctx)
		}).LiveOn(teamChannel(teamID), events.MonitorChecked{}),
	})
}

func Edit(r *web.Request) *web.Response {
	monitor, err := TeamMonitor(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Monitors/Edit", inertia.Props{"monitor": monitor})
}

func Update(r *web.Request) *web.Response {
	monitor, err := TeamMonitor(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MonitorForm]()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	if err := model.Update(r, &monitor, db.Values{
		"type":             form.Type,
		"name":             form.Name,
		"target":           form.Target,
		"interval_seconds": form.IntervalSeconds,
		"timeout_seconds":  form.TimeoutSeconds,
		"expected_status":  form.ExpectedStatus,
		"keyword":          form.storedKeyword(),
		"next_check_at":    db.Raw("case when is_paused then next_check_at else ? end", now),
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("monitors.show", "monitor", &monitor)
}

func Destroy(r *web.Request) *web.Response {
	monitor, err := TeamMonitor(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &monitor); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("monitors.index")
}

func teamChannel(teamID int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("teams.%d", teamID))
}

func TeamMonitor(r *web.Request) (models.Monitor, error) {
	monitor, err := model.FromRoute[models.Monitor](r, "monitor")
	if err != nil {
		return monitor, err
	}

	if monitor.TeamID != models.CurrentUser(r).TeamID {
		return monitor, &web.Error{Status: http.StatusNotFound}
	}

	return monitor, nil
}
