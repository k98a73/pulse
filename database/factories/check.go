package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Check = factory.New(func(fake *factory.Faker) models.Check {
	return models.Check{
		CheckedAt:  fake.Now(),
		Ok:         true,
		StatusCode: new(int64(200)),
		LatencyMS:  120,
	}
}).For("monitor", Monitor)

func Failed(_ *factory.Faker, check *models.Check) {
	check.Ok = false
	check.Error = new("expected status 200, got 500")
	check.StatusCode = new(int64(500))
}
