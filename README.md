# pulse
Uptime monitoring and status pages, built with Laravel for Go

## System architecture

![Pulse system architecture](docs/architecture/pulse-system.drawio.svg)

The SVG embeds the draw.io source, so it can be opened and edited at [app.diagrams.net](https://app.diagrams.net/) (File > Open). The editable source is [`docs/architecture/pulse-system.drawio`](docs/architecture/pulse-system.drawio).

Legend:

- **Solid**: production as deployed from `main`.
- **Dashed or faded**: exists only on the `claude/K98-69-daily-uptime-rollup` branch and is not deployed yet. Once that branch is merged and deployed, these become the production setup, and `queue:work` and `schedule:work` are removed from the container.
- **Unverified**: UptimeRobot, the Cloud Monitoring uptime check, and the Cloudflare DNS settings are taken from `docs/agents/operations.md`. Their configuration is outside this repository and has not been checked against the live services.
