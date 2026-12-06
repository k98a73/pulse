# Pulse — Product Overview

Read this when working on domain features (monitors, checks, incidents, status pages) or when you need the data model or roadmap.

## What it is

Pulse is a multi-tenant uptime monitoring service with public status pages. Users register targets (URL / TCP / keyword / SSL expiry); a background engine checks them periodically; downtime and recovery trigger notifications (Slack / email) and live dashboard updates. An unauthenticated public status page at `/status/<team>` publishes uptime history and availability percentage.

- Serving model: subdomain-based — `pulse.<custom-domain>` per tenant.
- Repository: `k98a73/pulse` (public, MIT).

## Data model (planned)

```
users                 : id, password, remember_token (auth.Session)
teams                 : tenant; owns the public page slug
monitors              : team_id, name, type (http|tcp|keyword), target,
                        interval_seconds, timeout_seconds, expected_status,
                        keyword, is_paused
checks                : monitor_id, checked_at, ok, status_code, latency_ms, error
incidents             : monitor_id, started_at, resolved_at, reason
notification_channels : team_id, type (slack|mail|webhook), target
status_pages          : team_id, slug, title, is_public
```

## Roadmap

1. **MVP**: HTTP checks + persisted results + monitor index/show + Slack notifications.
2. **Realtime**: Reverb broadcasting + Inertia live props for push updates.
3. **Advanced**: keyword/TCP/SSL check types, incident aggregation and uptime percentage, more notification channels, public page customization.
