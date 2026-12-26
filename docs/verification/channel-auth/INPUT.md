# channel authorization (routes/channels.go)

Source: `routes/channels.go` at branch claude/K98-66-reverb-live-dashboard. The Go callback is
`strconv.FormatInt(user.TeamID, 10) == r.PathValue("team")`, returning `(bool, error)`.
Informal spec: a signed-in user may subscribe to the private channel `teams.{team}` only when `{team}` is the user's own team id.
Choices the spec leaves open: canonical decimal segments only (the encoding works over integer team ids; non-canonical segments such as "01" fail the Go string comparison and are outside this encoding, recorded in LEDGER.md).
Lawful domain: team ids are positive integers.
