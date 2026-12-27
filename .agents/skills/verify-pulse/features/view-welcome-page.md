# View the welcome page

Any visitor — signed in or not — can open `/` and see the Pulse welcome page: a decorative WebGPU terrain scene with a footer crediting Laravel for Go and linking to the framework docs.

## Sub-features

- `welcome-render` serves a 200 page at `/`. The document title is `Pulse`, the app name.
- `welcome-footer` shows the Laravel logo image and a `Documentation` external link.
- `welcome-terrain` renders the animated terrain canvas in WebGPU-capable browsers.

## How to get to it (user POV)

- Navigate to `http://127.0.0.1:$PORT/` — no auth required.

## Driving it with playwright-mcp

Preconditions:

- Pulse is healthy (Doctor passed). No login needed.

- **Render.** `browser_navigate` to `/`, `browser_snapshot` → page title `Pulse`; footer contains the `Documentation` link and the Laravel logo image.
- **Proof.** Screenshot into `$EVIDENCE_DIR/welcome/` plus the ARIA snapshot. A `curl -s -o /dev/null -w '%{http_code}' /` = 200 transcript is a cheap supplemental artifact.

## Gotchas

- The terrain uses WebGPU; headless Chromium may leave the canvas blank while the page still renders fine. A blank canvas is **not** a failure — the proof is the 200, title, and footer. Note in evidence whether the canvas painted.
- The page title is `Pulse` (observed 2026-12-27 on the scratch instance; the title follows `APP_NAME` in `.env.example`). An earlier version of this map said `Laravel`; a title of `Laravel` now means the app name is not set, so check `APP_NAME` before calling it a regression.
- The welcome page has **no login link** — reaching `/login` requires typing the URL, which surprises agents looking for a nav.
- `/` and `/login` are the public pages (`/login` is guest-only, so signed-in users are redirected away). The planned `/status/<team>` pages do not exist yet — do not map them.
