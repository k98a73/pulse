package queuework

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/queue"
	"go.laravel.com/web"
)

// budget stays under the one-minute schedule, so runs do not overlap.
const budget = 50 * time.Second

// Store runs queued jobs until the queue is empty or the budget ends. Cloud Scheduler
// calls it every minute, so the container only needs CPU while a request runs.
func Store(r *web.Request) *web.Response {
	ctx, cancel := context.WithTimeout(r, budget)
	defer cancel()

	q := queue.From(ctx)
	connection := q.DefaultConnection()
	name, ok := q.QueueOf(connection)
	if !ok {
		return web.Fail(fmt.Errorf("queue connection %q isn't defined", connection))
	}

	worker, err := q.Worker(connection)
	if err != nil {
		return web.Fail(err)
	}

	for ctx.Err() == nil {
		job, err := worker.Reserve(ctx, []string{name})
		if err != nil {
			return web.Fail(err)
		}
		if job == nil {
			break
		}
		if _, err := worker.Process(ctx, job); err != nil {
			return web.Fail(err)
		}
	}

	return web.NoContent()
}
