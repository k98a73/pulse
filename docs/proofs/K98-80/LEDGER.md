# Approximation ledger: checks.broadcastFailures (lean model, add / count / first)

| construct | Go (checks/checks.go) | class | notes |
|---|---|---|---|
| count increment under lock | `f.count++` inside `mu.Lock` | exact | the model is sequential; the lock is not modeled, so concurrent interleavings are covered only by the Go race test |
| first failure | `if f.count == 0 { f.first = err }` | exact | modeled as `Option`; the error value is abstract |
| report | `fmt.Errorf("%d ...: %w", count, first)` | over | the message text and the wrapping (`errors.Is`) are not modeled |
| zero failures | `reportError` returns nil | exact | `no_failure_no_error` |

Caveat: the proof is over the Lean model. It does not prove the Go code. The lock and the error wrapping are the open gaps.
