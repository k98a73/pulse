package middleware

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

// RequireCronToken admits only requests that carry CRON_TOKEN as a bearer token.
// An empty token admits nothing, so a missing secret fails closed.
type RequireCronToken struct{}

func (RequireCronToken) Handle(r *web.Request, next web.Next) *web.Response {
	token := services.From(r).Cron.Token
	if token == "" || subtle.ConstantTimeCompare([]byte(r.BearerToken()), []byte(token)) != 1 {
		return web.Abort(http.StatusUnauthorized)
	}

	return next(r)
}
