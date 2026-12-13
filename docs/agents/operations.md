# Pulse — Operations

Read this when working on deployment, production configuration, CI, or repository settings.

## Environment

- Never commit `.env` (contains `APP_KEY` and secrets). Keep `.env.example` updated with placeholders.
- Production requires `APP_ENV=production` and `APP_DEBUG=false`.
- Local dev DB is SQLite (`DATABASE_URL=sqlite:storage/database.sqlite`).

## Deployment

- Ships as a single resident Go binary (systemd / container / Laravel Cloud). **Cannot run on Cloudflare Workers.**
- Scheduler: production cron `* * * * * ./app schedule:run` (automatic on Laravel Cloud).
- Queue worker: run `./app queue:work` as a resident process.
- Broadcasting requires Reverb: `laravel reverb:start` locally; managed Reverb on Laravel Cloud recommended for production.

## GitHub repository settings

- Description: `Uptime monitoring and status pages, built with Laravel Go`
- Topics: `laravel`, `go`, `uptime-monitoring`, `status-page`, `inertiajs`, `react`
- Protect `main` (PR required); CI runs `go build` / `go vet` / `go test` + `npm run check`.
- Dependabot (go modules) and secret scanning / push protection enabled.

## Production monitoring

Production runs on Cloud Run (service `pulse`, project `pulse-517508`, asia-northeast1) as a single container: `serve` + `queue:work` + minute-aligned `schedule:run` loop + Reverb (see `docker-entrypoint.sh`). Monitoring layers:

- **Uptime check**: Cloud Monitoring uptime check `pulse-up` probes `https://pulse.k98a73.com/up` every 60s from USA/EUROPE/ASIA_PACIFIC (5 checker locations, ~216k executions/month, within the 1M free allotment). Alert policy "Pulse /up uptime check failing" fires when 2+ regions fail for 3 minutes. UptimeRobot watches the `run.app` URL independently, so a domain/Cloudflare failure can be told apart from an app failure.
- **Cloud Run alerts**: "Pulse 5xx responses spiking" (>5 5xx in 5 minutes) and "Pulse memory utilization high" (median >85% for 5 minutes), both notifying the `delpiero8731@gmail.com` email channel.
- **Error tracking**: Sentry via `SENTRY_DSN` (slog handler + report hook in `bootstrap/app.go`); traces via the `OTEL_EXPORTER_OTLP_TRACES_*` variables in `.env.example`. Keep `OTEL_TRACES_SAMPLER_ARG` low (0.1) to stay inside the free 5M spans/month.
- **Background heartbeats**: the scheduler pings `HEALTHCHECKS_SCHEDULER_PING_URL` every minute and dispatches `jobs.PingQueueHeartbeat` every minute, which pings `HEALTHCHECKS_QUEUE_PING_URL` only when a worker actually processes it. Empty URLs disable the pings (local dev). Recommended Healthchecks.io settings: period 2 minutes, grace 5 minutes.
- **External watchdog**: UptimeRobot (free) watches `/up` independently of GCP so a GCP-wide outage or project misconfiguration still pages us.

Silent failure modes this covers: web down (uptime check), scheduler loop dead (scheduler heartbeat goes silent), queue worker dead (queue heartbeat goes silent), exceptions (Sentry), infra 5xx and memory pressure (Cloud Run alerts).

