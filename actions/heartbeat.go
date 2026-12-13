package actions

import (
	"context"
	"log/slog"

	"go.laravel.com/httpclient"
)

// PingHeartbeat performs a best-effort ping of a heartbeat URL such as a
// Healthchecks.io check. The ping is the signal, so failures are logged but
// never returned: an unreachable receiver already means silence on its end.
func PingHeartbeat(ctx context.Context, url string) {
	if url == "" {
		return
	}

	res, err := httpclient.Get(ctx, url)
	if err != nil {
		slog.WarnContext(ctx, "Heartbeat ping failed.", "error", err)
		return
	}
	if res.Failed() {
		slog.WarnContext(ctx, "Heartbeat ping answered with a failed status.", "status", res.Status)
	}
}
