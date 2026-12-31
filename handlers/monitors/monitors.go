package monitors

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/checks"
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
	isSSL := f.Type == models.MonitorTypeSSL

	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.MonitorTypeHTTP, models.MonitorTypeTCP, models.MonitorTypeSSL)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Target,
			rule.Required,
			rule.Max(models.MaxTargetLength),
			rule.When(isHTTP, rule.URL, rules.PublicURL{}),
			rule.When(isTCP || isSSL, rules.PublicHostPort{}),
		),
		rule.Field(&f.IntervalSeconds, rule.Required, rule.Min(30), rule.Max(models.MaxIntervalSeconds)),
		rule.Field(&f.TimeoutSeconds, rule.Required, rule.Min(1), rule.Max(min(f.IntervalSeconds, models.MaxTimeoutSeconds))),
		rule.Field(&f.ExpectedStatus, rule.When(isHTTP, rule.Required, rule.Between(100, 599))),
		rule.Field(&f.Keyword, rule.When(isHTTP, rule.Max(255))),
	)
}

// monitorView flattens into the monitor's JSON and adds what the pages derive its status from.
type monitorView struct {
	models.Monitor
	OpenIncident *models.Incident `json:"open_incident"`
	LatestCheck  *models.Check    `json:"latest_check,omitzero"`
}

func withOpenIncident(ctx context.Context, monitor models.Monitor) (monitorView, error) {
	open, err := checks.OpenIncidents(ctx, []int64{monitor.ID})
	if err != nil {
		return monitorView{}, err
	}

	view := monitorView{Monitor: monitor}
	if incident, ok := open[monitor.ID]; ok {
		view.OpenIncident = &incident
	}

	return view, nil
}

func teamMonitorViews(ctx context.Context, teamID int64) ([]monitorView, error) {
	monitors, err := model.Query[models.Monitor]().
		WhereEq("team_id", teamID).
		Latest("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, len(monitors))
	for i, monitor := range monitors {
		ids[i] = monitor.ID
	}
	open, err := checks.OpenIncidents(ctx, ids)
	if err != nil {
		return nil, err
	}

	latest, err := checks.LatestChecks(ctx, teamID)
	if err != nil {
		return nil, err
	}

	views := make([]monitorView, len(monitors))
	for i, monitor := range monitors {
		views[i] = monitorView{Monitor: monitor}
		if incident, ok := open[monitor.ID]; ok {
			views[i].OpenIncident = &incident
		}
		if check, ok := latest[monitor.ID]; ok {
			views[i].LatestCheck = &check
		}
	}

	return views, nil
}

func Index(r *web.Request) *web.Response {
	teamID := models.CurrentUser(r).TeamID

	return inertia.Render("Monitors/Index", inertia.Props{
		"monitors": inertia.Lazy(func(ctx context.Context) ([]monitorView, error) {
			return teamMonitorViews(ctx, teamID)
		}).LiveOn(events.TeamChannel(teamID), events.MonitorChecked{}),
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
		"monitor": inertia.Lazy(func(ctx context.Context) (monitorView, error) {
			return withOpenIncident(ctx, monitor)
		}).LiveOn(events.TeamChannel(teamID), events.MonitorChecked{}),
		"checks": inertia.Lazy(func(ctx context.Context) ([]models.Check, error) {
			return model.Query[models.Check]().
				WhereEq("monitor_id", monitor.ID).
				Latest("checked_at").
				OrderByDesc("id").
				Limit(10).
				Get(ctx)
		}).LiveOn(events.TeamChannel(teamID), events.MonitorChecked{}),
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

	if err := updateMonitor(r, &monitor, form); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("monitors.show", "monitor", &monitor)
}

// An incident belongs to the check that failed, so changing the target or type closes it.
func updateMonitor(ctx context.Context, monitor *models.Monitor, form MonitorForm) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// The lock keeps a check of the old target from opening an incident after this closes it.
		current, err := model.Query[models.Monitor]().WhereEq("id", monitor.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		targetChanged := current.Target != form.Target
		typeChanged := current.Type != form.Type
		*monitor = current

		if err := model.Update(ctx, monitor, db.Values{
			"type":             form.Type,
			"name":             form.Name,
			"target":           form.Target,
			"interval_seconds": form.IntervalSeconds,
			"timeout_seconds":  form.TimeoutSeconds,
			"expected_status":  form.ExpectedStatus,
			"keyword":          form.storedKeyword(),
			"next_check_at":    db.Raw("case when is_paused then next_check_at else ? end", date.Now(ctx)),
		}); err != nil {
			return err
		}
		if !targetChanged && !typeChanged {
			return nil
		}
		// A certificate's warnings belong to the target that was checked, so they start over.
		if _, err := model.Query[models.Monitor]().WhereEq("id", monitor.ID).
			Update(ctx, db.Values{"ssl_expires_at": nil, "ssl_warned_within_days": 0}); err != nil {
			return err
		}

		return checks.CloseIncident(ctx, monitor.ID)
	})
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
