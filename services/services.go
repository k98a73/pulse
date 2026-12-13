package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Healthchecks Healthchecks
}

type Healthchecks struct {
	SchedulerPingURL string
	QueuePingURL     string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Healthchecks: Healthchecks{
			SchedulerPingURL: env.String("HEALTHCHECKS_SCHEDULER_PING_URL", ""),
			QueuePingURL:     env.String("HEALTHCHECKS_QUEUE_PING_URL", ""),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
