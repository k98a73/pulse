package routes

import (
	"strconv"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

// Only members of a team may follow its monitors in realtime.
func Channels(channel *routing.Channels) {
	channel.Private("teams.{team}", func(r *web.Request, user *models.User) (bool, error) {
		return strconv.FormatInt(user.TeamID, 10) == r.PathValue("team"), nil
	})
}
