package teams

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r, "team")
	if err != nil {
		return web.Fail(err)
	}

	if team.ID != models.CurrentUser(r).TeamID {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Team", inertia.Props{"team": team})
}
