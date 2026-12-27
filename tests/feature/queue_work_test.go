package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func queueWorkClient(t *testing.T, env ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return tests.New(t, append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"CRON_TOKEN":       testCronToken,
			"QUEUE_CONNECTION": "database",
		}),
	}, env...)...).FreezeSecond()
}

func TestCronQueueWorkRejectsRequestsWithoutAToken(t *testing.T) {
	// Given: a configured token and a database queue.
	client := queueWorkClient(t)

	// When: the endpoint is called without a bearer token.
	// Then: it answers 401.
	client.Post("/cron/queue-work", url.Values{}).AssertStatus(http.StatusUnauthorized)
}

func TestCronQueueWorkAnswersNoContentWhenTheQueueIsEmpty(t *testing.T) {
	// Given: a configured token and an empty database queue.
	client := queueWorkClient(t)

	// When: the scheduler calls the endpoint with the token.
	// Then: it drains nothing and answers 204.
	client.WithToken(testCronToken).Post("/cron/queue-work", url.Values{}).AssertStatus(http.StatusNoContent)
}
