---
name: verify-pulse
description: Drive the real Pulse web app end to end to prove user-visible behavior — launch a scratch instance, log in through the browser, exercise features the way a user would, and capture evidence. Use whenever you change routes, handlers, Inertia pages, or auth and need to show the app still works, or when asked to "verify", "prove", or "show" behavior in the running app.
---

# Verify Pulse

Pulse is a Laravel for Go app with an Inertia + React frontend. The primary user surface is the **web UI** (`/` welcome page, `/login`, `/dashboard`, `/monitors`). Secondary surfaces: the `go run .` console commands (`team:create`, `user:create`, `migrate`, …) and the JSON API (`/api/version`). This skill drives the web UI with the Playwright MCP server.

**CRITICAL — never touch the repo `.env` database.** The checked-out `.env` in this repo points `DATABASE_URL` at a real shared Postgres instance. Every command in this skill MUST run with `DATABASE_URL` (and the other env vars below) set explicitly, or you will migrate, seed, and write test data into a shared database. If you see a Postgres URL in your shell env, stop.

## Run layout

One verification run = one scratch dir + one port. Runs are isolated: two runs can coexist because each gets its own sqlite file and port. Never drive an instance you did not launch.

```bash
RUN_ID="$(date +%Y%m%d-%H%M%S)-$$"
RUN_DIR="$(mktemp -d /tmp/pulse-verify-${RUN_ID}-XXXX)"
PORT=8799                    # any free port; check with `lsof -ti :8799` (expect no output)
EVIDENCE_DIR="$RUN_DIR/evidence"; mkdir -p "$EVIDENCE_DIR"

# Required env for EVERY `go run .` invocation in this run:
export DATABASE_URL="sqlite:$RUN_DIR/database.sqlite"
export APP_URL="http://127.0.0.1:$PORT"
export OTEL_SDK_DISABLED=true
export BROADCAST_CONNECTION=discard
export QUEUE_CONNECTION=sync
export SESSION_DRIVER=database
export CACHE_STORE=database
export APP_ENV=local APP_NAME=Pulse                       # APP_ENV defaults to production and makes migrate prompt
export APP_KEY="base64:$(openssl rand -base64 32)"        # serve and crypt fail without it; generate per run, never reuse .env
```

## Launch

```bash
# 1. Frontend assets. public/build is gitignored; rebuild if manifest is
#    missing or your change touched resources/js or resources/css.
test -f public/build/manifest.json || { test -d node_modules || npm ci; npm run build; }

# 2. Empty-DB bootstrap: migrate, then seed a team + user.
go run . migrate --force                                      # "N migrations ran." (--force skips the production prompt)
go run . team:create "Verify Team" --slug verify

# user:create prompts for the password on a TTY and fails with "nobody can give one"
# when stdin is a pipe. Drive a pseudo-terminal instead (works on Linux and macOS):
#   python3 -I - <<'PY'
#   import os, pty, time
#   pid, fd = pty.fork()
#   if pid == 0: os.execvp("go", ["go", "run", ".", "user:create", "Verify User", "verify@example.com", "--team", "verify"])
#   buf = b""
#   while True:
#       try: data = os.read(fd, 1024)
#       except OSError: break
#       if not data: break
#       buf += data
#       if b"assword" in buf: os.write(fd, b"verify-pass-123\r"); buf = b""
#   os.waitpid(pid, 0)
#   PY

# 3. Serve in the background and record the pid.
go run . serve --port "$PORT" > "$RUN_DIR/serve.log" 2>&1 &
echo $! > "$RUN_DIR/serve.pid"
```

Ready when **all** of these hold:

- `$RUN_DIR/serve.log` contains `Server running at http://127.0.0.1:$PORT`
- `curl -sf http://127.0.0.1:$PORT/up` returns 200
- `curl -s http://127.0.0.1:$PORT/login | grep -o '"component":"Login"'` matches — proves Inertia is rendering, not just that the port answers

Teardown is in **Cleanup** below — always run it, even after a failed drive.

## Doctor

One read-only check to run whenever anything looks off, before driving:

```bash
curl -sf "http://127.0.0.1:$PORT/up" \
  && lsof -nP -i ":$PORT" | grep LISTEN \
  && curl -s "http://127.0.0.1:$PORT/api/version" \
  && sqlite3 "$RUN_DIR/database.sqlite" "select slug from teams where slug='verify'; select email from users;"
```

Pass = `/up` is 200, something we started owns the port, `/api/version` returns `{"laravel":"<version>"}`, and the seeded `verify` team / `verify@example.com` user exist. Fail = do not drive; re-check `serve.log` and the env vars.

## Drive

Use the **Playwright MCP** tools. Take an ARIA snapshot (`browser_snapshot`) after each navigation, then act on `ref` handles — they are stable per snapshot. Stable handles in this app:

| Page | Handles (ARIA) |
|---|---|
| `/login` | textbox `Email`, textbox `Password`, checkbox `Remember me`, button `Log in` |
| `/dashboard` | button `Log out`, link `Monitors`, text `Team: <name>` |
| `/monitors` | heading `Monitors`, link `New monitor`, per-row link `<name>`, buttons `Edit` / `Pause|Resume` / `Delete`, link `Back to dashboard` |
| `/monitors/create` & `/{id}/edit` | textbox `Name`, textbox `Target URL`, spinbutton `Interval (s)`, `Timeout (s)`, `Expected status`, textbox `Keyword (optional)`, submit button, link `Cancel` |
| `/{id}` show | heading `<name>`, badge `Active|Paused`, buttons `Edit` / `Pause|Resume` / `Delete`, link `Back to monitors` |
| delete dialog | `AlertDialog` titled `Delete this monitor?` with buttons `Cancel` and `Delete forever` |

`browser_fill_form` fields use keys `target` (the snapshot ref), `type`, `value`, plus `element`/`name` descriptions. Login flow that is known to work:

```
browser_navigate   → http://127.0.0.1:$PORT/login
browser_snapshot   → grab refs
browser_fill_form  → Email=verify@example.com, Password=verify-pass-123
browser_click      → button "Log in"      → lands on /dashboard
```

Features and their exact recipes live in `features/` — read `features/README.md` first, then the file for the feature you are proving.

## Evidence

Proof goes in `$EVIDENCE_DIR` (`/tmp/pulse-verify-<run>/evidence/`). Standards:

- Exercise the **real user path** — browser clicks and form posts, not `sqlite3` writes or internal endpoints. The only allowed shortcut is seeding via `team:create`/`user:create`, which are shipped app commands.
- Capture the **action and the resulting state**: an ARIA snapshot or screenshot *before* acting plus one after. For mutations, also capture a read-only second view — reopen the record from its list, or `sqlite3 "$RUN_DIR/database.sqlite" "select …"` to show the row.
- **Playwright MCP file quirk:** this MCP server's filesystem is sandboxed to its own allowed roots, which may point at a *different* project — passing an absolute `filename` inside this repo or `$EVIDENCE_DIR` fails with `File access denied`. So: call `browser_take_screenshot` with **no** `filename`, read the `.playwright-mcp/<name>.png` path it returns, then `mv` that file into `$EVIDENCE_DIR/` with a meaningful name (`find /Users/a7n/ghq/github.com/*/.playwright-mcp -name '<name>.png'` if the root is unclear). Same for `browser_snapshot` output — it returns the YAML inline; save it yourself.
- Record with each artifact: the feature file it came from, the URL, and the action taken.
- Report unreachable paths as failures with the attempted command — never substitute a different path and call it verified.

## Cleanup

Run all of this, even after failures. It removes the instance and scratch state; it never removes `$EVIDENCE_DIR`.

```bash
# Stop only what this run started (the port is ours; kill its owners —
# `go run` leaves a child binary, so kill both PIDs).
kill $(cat "$RUN_DIR/serve.pid") 2>/dev/null
kill $(lsof -ti :$PORT) 2>/dev/null

# Close the browser tab.
#   playwright MCP: browser_close

# Drop scratch state; keep evidence and serve.log.
rm -f "$RUN_DIR/database.sqlite"*
```

Then confirm: `lsof -ti :$PORT` prints nothing, `ls "$EVIDENCE_DIR"` still shows your artifacts.

## Helpers

No scripts are shipped; every step above is a literal command. The PTY trick for `user:create` is the only non-obvious one — see Launch step 2.
