# Pulse — Operations

Read this when working on deployment, production configuration, CI, or repository settings.

## Environment

- Never commit `.env` (contains `APP_KEY` and secrets). Keep `.env.example` updated with placeholders.
- Production requires `APP_ENV=production` and `APP_DEBUG=false`.
- Local dev DB is SQLite (`DATABASE_URL=sqlite:storage/database.sqlite`).

## Deployment

- Production runs as Cloud Run service `pulse` in `asia-northeast1`, using Supabase PostgreSQL. **Cannot run on Cloudflare Workers.**
- The container runs startup migrations, the web server, and Reverb (when `REVERB_ENABLED` is true). It runs no queue worker and no scheduler loop. Cloud Scheduler calls the `/cron/*` routes instead, so the service can scale to zero. Deploy with `--min-instances=0 --max-instances=1 --cpu-throttling` (request-based billing) and `QUEUE_CONNECTION=database`. Queued jobs are drained by `POST /cron/queue-work`, which Cloud Scheduler calls every minute. Each saved check publishes `MonitorChecked` at once through `BroadcastNow`, not through the database queue, so dashboard updates are not delayed by the queue. With `BROADCAST_CONNECTION=log` it only writes a log line. With `reverb` (Pusher) each publish is capped at 2 seconds (`reverbPublishTimeout` in `bootstrap/app.go`), inside an outer 5-second bound (`checks.broadcastTimeout`). Failed or slow broadcasts are counted per sweep, and each sweep with at least one reports a single error (ERROR log plus `laravel.Report`, which reaches Sentry) carrying the count, the failed monitor IDs (ascending; beyond 20 IDs the rest is shown as `ほか N 件`), and the first failure. The count covers only the monitors that ran before the budget ran out. A sweep without failures reports nothing, and no broadcast failure fails the sweep. A broadcast is sent once, with no retry. `SendSlackNotification` retries with `JobOptions` (3 tries, 10 s and 1 min backoff).
- CI runs on pull requests and on pushes to `main` only; other branch pushes do not trigger it. A newer push to a PR cancels its running CI. When a change touches only `docs/`, `.claude/`, `.agents/`, `pstack/`, `.vscode/`, top-level `*.md`, `LICENSE` or the PR template, the Go, frontend and deploy jobs are skipped; Betterleaks still scans every PR. `main` requires a pull request (no approvals) and the `Detect changes`, `Betterleaks`, `Go` and `Frontend` checks, for admins too; a skipped job counts as passing. Renaming one of these jobs also requires updating the branch protection.
- Pushes to `main` run the CI `build` job beside the Go and frontend jobs. It builds the binary and assets on the runner (Go build cache via `actions/cache`), packages them with the Dockerfile by replacing its `app` and `assets` stages (`--build-context`), and pushes the image to Artifact Registry. When all three pass, the `deploy` job deploys that image to Cloud Run and checks `https://pulse.k98a73.com/up`. An image pushed by a run whose tests fail stays in the registry undeployed.
- `docker build .` still builds everything from source. A build flag or Node version changed in the Dockerfile must also be changed in the `build` job.
- GitHub Actions authenticates with Workload Identity Federation. Do not add a long-lived service account key to GitHub secrets.
- The `production` GitHub environment is restricted to `main` and stores the GCP project, region, Artifact Registry repository, deploy service account, runtime service account, and `APP_URL` as variables.
- Live dashboard updates: locally, run `go run . reverb:start` (see `docs/setup.md`). Production publishes through Pusher once the `production` variable `PUSHER_APP_KEY` is set (see "Pusher live updates" below). Until then the deploy sets `BROADCAST_CONNECTION=log`, so live updates are off. The container never runs Reverb in production (`REVERB_ENABLED=false`).

## Pusher live updates

The deploy job maps the Pusher settings only when the `production` variable `PUSHER_APP_KEY` is set. Then it sets `BROADCAST_CONNECTION=reverb`, `REVERB_APP_ID`, `REVERB_APP_KEY`, `REVERB_HOST=api-<cluster>.pusher.com`, `REVERB_PORT=443`, `REVERB_SCHEME=https`, and `REVERB_APP_SECRET` from Secret Manager. The build job passes `PUSHER_APP_KEY` and `PUSHER_APP_CLUSTER` to Vite as `VITE_PUSHER_APP_KEY` and `VITE_PUSHER_APP_CLUSTER`, which selects Echo's `pusher` broadcaster. The browser connects to Pusher's WebSocket host that the Pusher client derives from the cluster. The key and cluster are public, so they are variables, not secrets.

Setup, in this order:

1. Create a Pusher Channels app in the Pusher dashboard and pick its cluster (for example `ap3`). Keep the app secret out of chat, commits and shell history.
2. Create the Secret Manager secret `pulse-pusher-app-secret` from stdin (`--data-file=-`), then grant `roles/secretmanager.secretAccessor` on it to the runtime service account:
   `gcloud secrets create pulse-pusher-app-secret --data-file=- --project=<gcp-project-id>`
   `gcloud secrets add-iam-policy-binding pulse-pusher-app-secret --project=<gcp-project-id> --member=serviceAccount:<runtime-service-account> --role=roles/secretmanager.secretAccessor`
3. Set the `production` environment variables `PUSHER_APP_ID`, `PUSHER_APP_KEY` and `PUSHER_APP_CLUSTER`. Do this last. Once `PUSHER_APP_KEY` is set, the next deploy requires the secret from step 2 and the other two variables. The deploy job stops with an error if a variable is missing, and `gcloud run deploy` fails if the secret is missing, so nothing is left half-configured.
4. Push or merge to `main` to run the build and deploy. The deploy log shows the Cloud Run update. Then check it: open the dashboard in two browsers, run a check, and confirm the update reaches the second browser in Pusher's Debug Console. Not verified yet on a real Pusher app.

Rollback: delete the `PUSHER_APP_KEY` variable and redeploy from `main`. The next deploy sets `BROADCAST_CONNECTION=log` again and builds without the Pusher client. The old secret mapping stays on the service, but it is unused.

Limits: each `MonitorChecked` message is far below Pusher's 10 KB data limit, and the events API takes up to 100 channels per request. Each team has one channel. Check the Pusher plan's message and connection limits before relying on live updates; they were not checked here.

## GitHub repository settings

- Description: `Uptime monitoring and status pages, built with Laravel Go`
- Topics: `laravel`, `go`, `uptime-monitoring`, `status-page`, `inertiajs`, `react`
- Protect `main` (PR required); CI runs `go build` / `go vet` / `go test` + `npm run check`.
- Dependabot (go modules) and secret scanning / push protection enabled.

## Production monitoring

`<gcp-project-id>` and `<notification-email>` are placeholders. The real GCP project ID is in the `production` GitHub environment variables, and the notification address is the email channel in Cloud Monitoring.

Production runs on Cloud Run (service `pulse`, project `<gcp-project-id>`, asia-northeast1) as one container: `serve` (plus Reverb when enabled; see `docker-entrypoint.sh`). Checks and the daily roll-up are driven by Cloud Scheduler (see "Scheduled work" below). Monitoring layers:

- **Uptime check**: Cloud Monitoring uptime check `pulse-up` probes `https://pulse.k98a73.com/up` every 60s from USA/EUROPE/ASIA_PACIFIC (5 checker locations, ~216k executions/month, within the 1M free allotment). Alert policy "Pulse /up uptime check failing" fires when 2+ regions fail for 3 minutes. UptimeRobot watches the `run.app` URL independently, so a domain/Cloudflare failure can be told apart from an app failure.
- **Cloud Run alerts**: "Pulse 5xx responses spiking" (>5 5xx in 5 minutes) and "Pulse memory utilization high" (median >85% for 5 minutes), both notifying the `<notification-email>` email channel.
- **Error tracking**: Sentry via `SENTRY_DSN` (slog handler + report hook in `bootstrap/app.go`); traces via the `OTEL_EXPORTER_OTLP_TRACES_*` variables in `.env.example`. Keep `OTEL_TRACES_SAMPLER_ARG` low (0.1) to stay inside the free 5M spans/month.
- **Background heartbeats**: `POST /cron/check-runs` pings `HEALTHCHECKS_SCHEDULER_PING_URL` after a sweep succeeds, so a failing sweep goes silent too. The queue heartbeat (`HEALTHCHECKS_QUEUE_PING_URL`) is not set by the deploy, so it does not ping in production unless it is configured by hand (see the deploy steps). Empty URLs disable the pings (local dev). Recommended Healthchecks.io settings for the scheduler check: period 2 minutes, grace 5 minutes.
- **External watchdog**: UptimeRobot (free) watches `/up` independently of GCP so a GCP-wide outage or project misconfiguration still pages us.

Silent failure modes this covers: web down (uptime check), Cloud Scheduler job not firing or failing (scheduler heartbeat goes silent; the scheduler job's failure log also shows it), exceptions (Sentry), infra 5xx and memory pressure (Cloud Run alerts).

## Scheduled work (Cloud Scheduler)

Production has no in-container scheduler. Two Cloud Scheduler HTTP jobs call the app. Both send `Authorization: Bearer <CRON_TOKEN>`, and the app answers `401` for a missing, wrong, or unset token (fail closed).

| Route | Scheduler job | Schedule | Work |
| --- | --- | --- | --- |
| `POST /cron/check-runs` | `pulse-due-checks` | `* * * * *` (UTC) | Runs every monitor whose `next_check_at` is due (at most 150 s of starts per call), then pings the scheduler heartbeat on success. |
| `POST /cron/uptime-rollups` | `pulse-uptime-rollups` | `5 0 * * *` (UTC) | Rolls up uptime per day and prunes checks older than 90 days (same as `commands/schedule.go`). |
| `POST /cron/queue-work` | `pulse-queue-work` | `* * * * *` (UTC) | Runs queued jobs (database queue) until the queue is empty or 50 s pass, so runs do not overlap. |

Behavior to know:

- Cloud Scheduler fires at most once a minute. A monitor interval below 60 s is therefore checked at most once a minute, and an interval of 30 to 59 s effectively becomes 60 s.
- A sweep starts no new monitor after 150 s and each check takes at most 60 s, so a call finishes in about 210 s. The route timeout is 240 s and the Cloud Run request timeout is 300 s (its default; not changed here). Monitors left over stay due and run in the next call.
- Two overlapping calls cannot store two checks for one due time: each monitor's `next_check_at` is claimed before its probe, and the second call skips it.
- A failed call returns `5xx`, which Cloud Scheduler records as a failed attempt. Heartbeat pings happen only after success.
- Local development is unchanged: `laravel schedule:work` still runs the same functions every 10 seconds and every minute.

### Setup and deploy order

Scheduler jobs are created before the merge in a paused state. The old revision keeps monitoring until the new one is live, so the gap is only the time between the deploy and the `resume` in step 4.

1. **Before merging**, create the token and store it in Secret Manager. Generate it locally and never print it. The runtime service account needs `roles/secretmanager.secretAccessor` on the secret.
   ```sh
   openssl rand -hex 32 | tr -d '\n' | gcloud secrets create pulse-cron-token --data-file=- --project=<gcp-project-id>
   gcloud run services update pulse --project=<gcp-project-id> --region=asia-northeast1 \
     --update-secrets=CRON_TOKEN=pulse-cron-token:latest
   ```
   The current revision still runs the old code, which ignores `CRON_TOKEN`. CI does not pass `CRON_TOKEN`, so later deploys should keep it. The reference does not state that `--update-secrets` merges with existing secrets. It is inferred from the contrast with `--set-secrets`, so check the existing env and secrets with `gcloud run services describe` after this command.
2. **Before merging**, create both jobs and pause them at once. Read the token into the shell without echoing it, then pass it in the header. The old revision does not serve `/cron/*`, but the jobs are paused, so nothing fires.
   ```sh
   read -rs CRON_TOKEN && export CRON_TOKEN
   gcloud scheduler jobs create http pulse-due-checks --project=<gcp-project-id> --location=asia-northeast1 \
     --schedule='* * * * *' --time-zone=Etc/UTC \
     --uri=https://pulse.k98a73.com/cron/check-runs --http-method=POST \
     --headers="Authorization=Bearer ${CRON_TOKEN}" --attempt-deadline=300s
   gcloud scheduler jobs create http pulse-uptime-rollups --project=<gcp-project-id> --location=asia-northeast1 \
     --schedule='5 0 * * *' --time-zone=Etc/UTC \
     --uri=https://pulse.k98a73.com/cron/uptime-rollups --http-method=POST \
     --headers="Authorization=Bearer ${CRON_TOKEN}" --attempt-deadline=300s
   gcloud scheduler jobs create http pulse-queue-work --project=<gcp-project-id> --location=asia-northeast1 \
     --schedule='* * * * *' --time-zone=Etc/UTC \
     --uri=https://pulse.k98a73.com/cron/queue-work --http-method=POST \
     --headers="Authorization=Bearer ${CRON_TOKEN}" --attempt-deadline=120s
   gcloud scheduler jobs pause pulse-due-checks --project=<gcp-project-id> --location=asia-northeast1
   gcloud scheduler jobs pause pulse-uptime-rollups --project=<gcp-project-id> --location=asia-northeast1
   gcloud scheduler jobs pause pulse-queue-work --project=<gcp-project-id> --location=asia-northeast1
   unset CRON_TOKEN
   ```
3. **Merge to `main`.** CI deploys the image with `--min-instances=0 --cpu-throttling` and `QUEUE_CONNECTION=database`. Checks are not run until step 4.
4. **Immediately after the deploy**, resume the three jobs, trigger the due-checks job by hand, and confirm the result:
   ```sh
   gcloud scheduler jobs resume pulse-due-checks --project=<gcp-project-id> --location=asia-northeast1
   gcloud scheduler jobs resume pulse-uptime-rollups --project=<gcp-project-id> --location=asia-northeast1
   gcloud scheduler jobs resume pulse-queue-work --project=<gcp-project-id> --location=asia-northeast1
   gcloud scheduler jobs run pulse-due-checks --project=<gcp-project-id> --location=asia-northeast1
   gcloud scheduler jobs describe pulse-due-checks --project=<gcp-project-id> --location=asia-northeast1
   ```
   The `run` command's reference does not say what it returns, so check the attempt's result in the `describe` output or the job's logs. A `204` from `POST /cron/check-runs` is the expected result. Then check that the Healthchecks scheduler check turns green.
5. **Queue Healthchecks check.** The deploy does not set `HEALTHCHECKS_QUEUE_PING_URL`, so the queue ping stays off unless it is set by hand. Check the queue check's state in the Healthchecks.io dashboard after the deploy; this change did not verify whether the worker sends that ping.

Flags verified against the gcloud reference (docs.cloud.google.com/sdk/gcloud/reference): `scheduler jobs create http` (`--schedule`, `--time-zone`, `--uri`, `--http-method`, `--headers`, `--attempt-deadline`, `--location`), `scheduler jobs pause`, `resume` and `run` (`--location`, `--project`), `secrets create --data-file=-`, `run services update` (`--update-secrets`, `--region`), and `run services update-traffic --to-revisions=REVISION-NAME=PERCENTAGE`.

Not verified: the maximum `--attempt-deadline` for HTTP targets (the reference gives no maximum), whether `asia-northeast1` is a Scheduler location (check with `gcloud scheduler locations list`), what `gcloud scheduler jobs run` returns, and the `describe` field names. Because the header is stored in the job's configuration, anyone with Scheduler viewer access in the project can read the token. Rotate it by changing the secret version, updating both jobs, and redeploying.

### Rollback

1. Pause the jobs: `gcloud scheduler jobs pause pulse-due-checks --project=<gcp-project-id> --location=asia-northeast1`, and the same for `pulse-uptime-rollups` and `pulse-queue-work`.
2. Send all traffic to the previous revision (the one deployed before this change, which had `QUEUE_CONNECTION=sync` and no `/cron/queue-work` route): `gcloud run services update-traffic pulse --project=<gcp-project-id> --region=asia-northeast1 --to-revisions=<previous-revision>=100`. The reference confirms the `REVISION-NAME=PERCENTAGE` form. How to list the previous revision's name is not verified: check the Cloud Console, or `gcloud run revisions list` (not checked against the reference).
3. Revert the commit on `main` so the next CI deploy does not roll the service forward again. Re-enable the queue Healthchecks check. Resume the jobs only once the code with the routes is back.

The claim before each probe keeps the two sides from double-storing checks during the switch, so running the old revision and the jobs together for a short time is safe.
