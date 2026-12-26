# breeze lane: team channel authorization (routes/channels.go)

Result: PASS `authorize_ok` (wp proof, sequential semantics).

Claim: for every entry state, `authorize` returns 1 exactly when the requested team equals the user's team, and 0 otherwise, and only those two values are returned.

Evidence: `breeze_check.py Verify.lean` prints `PASS authorize_ok (wp proof)`. The spec and the encoding are frozen (see LEDGER.md).

Limits: integer team ids only; decimal string comparison is modelled as integer equality (non-canonical segments are outside the encoding); the Go error return is not modelled. This is a proof of the encoding, not of the Go source itself.
