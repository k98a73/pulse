# uptime.go RollUpAndPrune: ledger

## Approximations

| source | encoding | class |
|---|---|---|
| `time.Time` and `utcMidnight` | integer UTC day index; `utcMidnight` is the identity, `checked_at < midnight(D)` is `day < D` | exact (time of day never affects the day-level comparisons; no DST in UTC) |
| `now.Add(-checkRetention)` then `utcMidnight` | `C := N - R` (days) | exact for UTC (AddDate on whole days) |
| `checkRetention = 90 * 24h` | input `R`, pre `0 ≤ R` | over the source: the proof covers every retention `R ≥ 0`, and the code is `R = 90` |
| `firstDayToTally`: `max(date)` present | `hasU = 1`, `U` | exact |
| `firstDayToTally`: `min(checked_at)` when no tally | `hasC = 1`, `O` | exact |
| both empty: `return err` with `!ok` | `G "skip" ::= 1` | exact |
| tally loop `for day := from; !day.After(yesterday)` | `WHILE d ≤ N-1`, `T := d`, `d := d+1`; `T` is the last tallied day | exact for the day sequence; `RollUpDay` (the per-day upsert) is abstracted to "day tallied" |
| `RollUpDay` contents (per monitor counts) | not modeled | abstracted away: only tally coverage matters for this property |
| check day `d` deleted iff `d < C` | the post `C ≤ T+1` | exact for integers |
| days before `from` | not modeled; assumption from the code's comment (tallied in order) | assumption A, not proven here |
| concurrent inserts into `checks` during the run | not modeled | under-approximation (no concurrency) |
| transaction boundaries | not modeled | out of scope |

## Spec

| conjunct | source |
|---|---|
| `post`: `skip = 1 ∨ C ≤ T + 1` | "no check is deleted uncounted" (comment on `RollUpAndPrune`); deleted days are `< C`, tallied days are `≤ T` |
| `pre`: `0 ≤ R`, `hasU, hasC ∈ {0,1}`, `hasU=1 → U ≤ N-1`, `hasC=1 → O ≤ N` | `U` is a past tallied day; check days are not in the future; flags are booleans |

## Mutant (sensitivity check, not the code)

`Mutant.lean`: the tally loop guard is `d < N - 1` instead of `d ≤ N - 1`. This is the plausible off-by-one on `!day.After(yesterday)`. The spec is unchanged.

## Frozen

frozen: 1dc37794d0fe06ba6175fdbb276c52626cf1e672412d6a2d61005f7706d64c3d
