# Pulse — Operations

Read this when working on deployment, production configuration, CI, or repository settings.

## Environment

- Never commit `.env` (contains `APP_KEY` and secrets). Keep `.env.example` updated with placeholders.
- Production requires `APP_ENV=production` and `APP_DEBUG=false`.
- Local dev DB is SQLite (`DATABASE_URL=sqlite:storage/database.sqlite`).

## Deployment

- Production runs as Cloud Run service `pulse` in `asia-northeast1`, using Supabase PostgreSQL. **Cannot run on Cloudflare Workers.**
- One container runs the Web server, queue worker, scheduler, and startup migrations. Keep `--min-instances=1`, `--max-instances=1`, and `--no-cpu-throttling` unless the deployment architecture changes.
- Pushes to `main` run the CI `deploy` job after the Go and frontend jobs pass. The job builds the Docker image, pushes it to Artifact Registry, deploys Cloud Run, and checks `https://pulse.k98a73.com/up`.
- GitHub Actions authenticates with Workload Identity Federation. Do not add a long-lived service account key to GitHub secrets.
- The `production` GitHub environment is restricted to `main` and stores the GCP project, region, Artifact Registry repository, deploy service account, runtime service account, and `APP_URL` as variables.
- Broadcasting requires Reverb: `laravel reverb:start` locally. Production currently sets `BROADCAST_CONNECTION=log` and `REVERB_ENABLED=false`.

## GitHub repository settings

- Description: `Uptime monitoring and status pages, built with Laravel Go`
- Topics: `laravel`, `go`, `uptime-monitoring`, `status-page`, `inertiajs`, `react`
- Protect `main` (PR required); CI runs `go build` / `go vet` / `go test` + `npm run check`.
- Dependabot (go modules) and secret scanning / push protection enabled.
