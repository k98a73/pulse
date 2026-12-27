# channel authorization: ledger

## Source

`routes/channels.go`: `strconv.FormatInt(user.TeamID, 10) == r.PathValue("team")`.

## Approximations

| source | encoding | class |
|---|---|---|
| team ids (`int64`) | unbounded `Int`, positive in the lawful domain | over (no overflow) |
| decimal string comparison | integer equality | under: a non-canonical segment such as `01` is refused by the Go code and is not modelled |
| `(bool, error)` return | `RETURN 1` / `RETURN 0`; the error path is not modelled | under |
| request path and `user` | globals `u` and `q` | exact |

## Spec

| conjunct | source |
|---|---|
| `r = 1 ↔ q = u` | "subscribe only to the user's own team" (`INPUT.md`) |
| `r ∈ {0, 1}` | the result is a boolean |
| checks `result 7 7 = 1`, `result 7 8 = 0` | the same-team and other-team cases |

## Frozen

frozen: b2a03389571cd1a096fc13b740931071b1aaba652ee22afdc40c6cbea7b93be0
