# Pulse — Architecture Plan

Read this when implementing the check engine, scheduling, events, broadcasting, or notifications — it maps each Pulse feature to the intended Laravel Go mechanism.

## Feature → framework mapping

| Feature | Mechanism |
|---|---|
| Periodic checks | Production: Cloud Scheduler calls `POST /cron/check-runs` each minute (`routes/cron.go`). Local: `schedule:work` sub-minute task. A claim on `next_check_at` before each probe stops duplicate checks. |
| Per-monitor interval | Ticks (`task` package): one goroutine-driven tick per monitor |
| Fan-out across N monitors | `task.Map` / `task.Each` with concurrency limit — never raw `go` statements |
| Check timeout | `task.Timeout`; `task.Sleep` for retry intervals |
| HTTP checks | HTTP Client (built-in retries and timeouts) |
| Persisting results | Queues — decouple check execution from DB writes |
| Down/recovery detection | Events (`MonitorDown` / `MonitorRecovered`) + listeners, decoupled from checks |
| Realtime UI | Broadcasting (Reverb) + Inertia live props; public channel for status pages, private for dashboards |
| Notifications | Notifications (multi-channel: Slack / mail / SMS) |
| Admin UI | Inertia + React + `auth.Session` |
| Public status page | Unauthenticated web route + Cache (short-TTL uptime aggregation) |

## Planned layout

```
checks/engine.go      task.Map fan-out + task.Timeout evaluation
checks/ticks.go       per-monitor tick registration/removal
handlers/monitors/    CRUD (Inertia)
handlers/status/      public status page
events/               MonitorDown, MonitorRecovered (BroadcastOn)
listeners/            NotifyDown, RecordIncident
jobs/                 PersistCheck, SendNotification
commands/schedule.go  local sub-minute check driver + daily aggregation + old-check pruning
routes/cron.go        bare routes for Cloud Scheduler (bearer token, middleware/cron.go)
resources/js/pages/   Dashboard, Monitors/*, Status/Show
routes/channels.go    private-channel authorization (team members only)
```

## Caveats

- Laravel Go is 0.x beta: verify the actual behavior of Ticks and sub-minute scheduled tasks at runtime before relying on them.
