package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Cron         Cron
	Healthchecks Healthchecks
}

type Cron struct {
	Token string
}

type Healthchecks struct {
	SchedulerPingURL string
	QueuePingURL     string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Cron: Cron{
			Token: env.String("CRON_TOKEN", ""),
		},
		Healthchecks: Healthchecks{
			SchedulerPingURL: env.String("HEALTHCHECKS_SCHEDULER_PING_URL", ""),
			QueuePingURL:     env.String("HEALTHCHECKS_QUEUE_PING_URL", ""),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
