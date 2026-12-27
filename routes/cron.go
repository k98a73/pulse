package routes

import (
	"time"

	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/checkruns"
	"app/handlers/queuework"
	"app/handlers/uptimerollups"
	"app/middleware"
)

// The route timeout must exceed the due-check budget plus one in-flight check,
// and stay under the Cloud Run request timeout.
const cronTimeout = 240 * time.Second

// Cron serves Cloud Scheduler. It is registered as a bare route, so no session or
// CSRF check applies and the bearer token is the only gate.
func Cron(route *routing.Router, cfg *config.Config) {
	route.Prefix("/cron").Middleware(middleware.RequireCronToken{}).Timeout(cronTimeout).Group(func(route *routing.Router) {
		route.Post("/check-runs", checkruns.Store)
		route.Post("/uptime-rollups", uptimerollups.Store)
		route.Post("/queue-work", queuework.Store)
	})
}
