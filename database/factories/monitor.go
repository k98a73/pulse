package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Monitor = factory.New(func(fake *factory.Faker) models.Monitor {
	return models.Monitor{
		Name:            fake.Company(),
		Type:            models.MonitorTypeHTTP,
		Target:          fake.URL(),
		IntervalSeconds: 60,
		TimeoutSeconds:  10,
		ExpectedStatus:  200,
		NextCheckAt:     new(fake.Now()),
	}
}).For("team", Team)

func Paused(_ *factory.Faker, monitor *models.Monitor) {
	monitor.IsPaused = true
	monitor.NextCheckAt = nil
}
