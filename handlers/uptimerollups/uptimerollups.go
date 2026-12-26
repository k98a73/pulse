package uptimerollups

import (
	"go.laravel.com/web"

	"app/checks"
)

func Store(r *web.Request) *web.Response {
	if err := checks.RollUpAndPrune(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
