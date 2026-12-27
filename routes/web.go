package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/monitors"
	"app/handlers/notificationchannels"
	"app/handlers/pauses"
	"app/handlers/sessions"
	"app/handlers/teams"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/teams/{team}", teams.Show).Name("teams.show")
		route.Post("/logout", sessions.Destroy)

		route.Resource("monitors", routing.Resource{
			Index:   monitors.Index,
			Create:  monitors.Create,
			Store:   monitors.Store,
			Show:    monitors.Show,
			Edit:    monitors.Edit,
			Update:  monitors.Update,
			Destroy: monitors.Destroy,
		})
		route.Get("/notification-channels", notificationchannels.Index).Name("notification-channels.index")
		route.Post("/notification-channels", notificationchannels.Store).Name("notification-channels.store")
		route.Delete("/notification-channels/{channel}", notificationchannels.Destroy).Name("notification-channels.destroy")

		route.Prefix("/monitors/{monitor}").Name("monitors.").Singleton("pause", routing.Singleton{
			Store:   pauses.Store,
			Destroy: pauses.Destroy,
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
