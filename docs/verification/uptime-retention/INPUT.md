# Input

Source: `checks/uptime.go` in the pulse repository (branch `claude/K98-69-daily-uptime-rollup`, HEAD `e84a1a2`), sha256 `4a92723d4cbf8e1b429da0b0fa72b841a628e9cb25e4b3df5c97880974fb74d3`. The source is not modified.

Entry: `RollUpAndPrune(ctx)`, its callees `firstDayToTally`, `RollUpDay`, and `pruneChecksBefore`.

## Informal specification (from the code's comments)

1. "tallies every day since the last tallied day, through yesterday, then deletes checks older than the retention window."
2. "Tallying first means a missed run is filled in on the next night, and no check is deleted uncounted."
3. `firstDayToTally`: "starts at the latest tallied day, which is re-tallied for safety. Days before it were tallied in order, so nothing earlier is missing."
4. `pruneChecksBefore` cut: "Cut at a whole day: deleting part of a day would make a later re-tally undercount it."

Property checked: a check is deleted only when its day has been tallied (day `d` with `d < C` must satisfy `d ≤ T`).

Choices the spec leaves open: a retention window of 90 days is the constant `checkRetention`; the encoding takes `R` as an input with `R ≥ 0`.
