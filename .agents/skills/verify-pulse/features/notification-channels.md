# Manage notification channels

A signed-in user opens `Notifications` from the monitor list, adds a Slack Incoming Webhook URL, sees that only Slack webhook URLs are accepted, sees the saved channel without its URL, and deletes it through a confirmation dialog. Incident messages are sent to each saved channel of the team.

## Sub-features

- `list-empty` shows `No notification channels` with the hint `Add a Slack webhook to hear about incidents.`
- `add-slack` saves a Slack Incoming Webhook URL (`https://hooks.slack.com/services/...`) and lists it.
- `reject-non-slack` refuses any other URL. Nothing is saved and no row appears.
- `hide-target` never shows the webhook URL in the page HTML after saving.
- `delete` asks for confirmation in a dialog, then removes the row.

## How to get to it (user POV)

- On `/monitors`, choose the `Notifications` link.
- Navigate directly to `/notification-channels` (signed in).

## Driving it with playwright-mcp

Preconditions:

- Logged in as `verify@example.com` (see `log-in-and-out.md`).
- Doctor passed at `http://127.0.0.1:$PORT`.

- **Open.** From `/monitors`, `browser_click` link `Notifications` → URL `/notification-channels`, heading `Notifications`, textbox `Slack Incoming Webhook URL`, button `Add Slack`, text `No notification channels`.
- **Reject.** Fill the textbox with `https://example.com/hook`, click `Add Slack`, reload `/notification-channels` → still `No notification channels`. `sqlite3`-equivalent check on `notification_channels` shows no new row.
- **Add.** Fill `https://hooks.slack.com/services/T000/B000/xyz`, click `Add Slack`, reload → one row with button `Delete`. The page HTML must not contain `T000/B000`.
- **Delete.** Click the row's `Delete` → alert dialog `Delete this channel?`; click its `Delete` button → reload shows `No notification channels` again.
- **Proof.** ARIA snapshot and screenshot after each step under `$EVIDENCE_DIR/notifications/`.

## Gotchas

- The page is reached only through the `Notifications` link on `/monitors`; there is no dashboard link.
- The dialog's confirm button is also named `Delete`; click the one inside the alert dialog, not the row trigger.
- Incident delivery (the Slack POST) is covered by feature tests in `tests/feature/slack_notifications_test.go`, not by this recipe. A live Slack post needs a real webhook, so this recipe stops at the saved channel.
