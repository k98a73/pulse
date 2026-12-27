package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var NotificationChannel = factory.New(func(fake *factory.Faker) models.NotificationChannel {
	return models.NotificationChannel{
		Type:   models.NotificationChannelTypeSlack,
		Target: "https://hooks.slack.com/services/T000/B000/" + fake.Unique().Slug(),
	}
}).For(Team, "team")
