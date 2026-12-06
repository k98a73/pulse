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
