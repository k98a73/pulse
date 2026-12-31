# Create and view an SSL certificate monitor

A signed-in user adds a monitor that watches a host's TLS certificate, picks `SSL certificate` as its type, and sees the certificate's expiry on the monitor's detail page. The monitor reports an expiry warning as a notification, not as a Down incident.

## Sub-features

- `create-ssl` stores an ssl monitor with a public `host:port` target. The form shows `Host and port` instead of `Target URL`, and hides `Expected status` and `Keyword`.
- `show-ssl` displays type `SSL certificate`, the target, and a `Certificate expires` row. Before the first successful check that row shows `—`.
- `create-ssl-validation` rejects a loopback or private target with an inline error and saves nothing.

## How to get to it (user POV)

- `New monitor` link on `/monitors` → `/monitors/create`, then choose `SSL certificate` in the `Type` select.
- The monitor's show page is reached from the list as in `manage-monitors.md`.

## Driving it with playwright-mcp

Preconditions:

- Logged in as `verify@example.com` (see `log-in-and-out.md`).
- Doctor passed at `http://127.0.0.1:$PORT`.

- **Create.** On `/monitors/create`, click the `Type` combobox and choose `SSL certificate` → textbox `Host and port` appears, `Expected status` and `Keyword (optional)` are gone. Fill `Name`=`Verify SSL`, `Host and port`=`1.1.1.1:443`, `Interval (s)`=300, `Timeout (s)`=10, then click `Create monitor` → show page reads `Type SSL certificate`, target `1.1.1.1:443`, and a `Certificate expires` row.
- **Validation.** Fill `Host and port`=`10.0.0.1:443` and submit → inline error on the field, nothing saved. Check with `sqlite3 "$RUN_DIR/database.sqlite" "select name,target from monitors where type='ssl';"`; it must not list `10.0.0.1:443`.
- **Proof.** Save ARIA snapshots and screenshots for the form and the show page under `$EVIDENCE_DIR/ssl-monitor/`, and keep the sqlite output as `ssl-monitors-row.txt`.

## Gotchas

- The `Type` control is a UI SDK `Select`, not a native `<select>`. Click the combobox, then the option by its role.
- `Certificate expires` stays `—` until a check succeeds. The sweep does not run in this scratch instance, so that row is expected to stay `—` here.
- The SSL warning notification (Slack) needs a sweep and a team Slack channel; it is not covered by this recipe.
