---- MODULE MonitorPauseStaleUpdate ----
\* Model of the pause/resume/update lifecycle of one row of the monitors
\* table. Every handler that touches the row does:
\*
\*   1. monitors.TeamMonitor / model.FromRoute -- SELECT the row (Begin here)
\*   2. a targeted UPDATE of only the columns the handler writes (Commit here)
\*
\* The SELECT and the UPDATE are separate TLC steps because they are
\* separate SQL statements in the Go code and another web request can
\* commit in between. The UPDATE does not use the selected row's pause or
\* scheduling values: pause/resume write constant values, and monitor update
\* computes next_check_at with a CASE expression over the row's current
\* is_paused value.
\*
\* Modeled columns only:
\*   row.paused    -- monitors.is_paused        (Monitor.IsPaused)
\*   row.scheduled -- monitors.next_check_at <> NULL (Monitor.NextCheckAt)
\* Fields that cannot affect scheduling (name, target, interval, ...) are
\* left out on purpose.

VARIABLES
  row,             \* the single monitors row being updated
  req,             \* in-flight web request per slot, or "idle"
  intendedPaused   \* is_paused written by the most recent pause/resume commit

Slots == {1, 2}    \* two concurrent web requests is enough to expose the race
\* idle request slot. kind = "idle" means the slot is free.
Idle == [kind |-> "idle", loaded |-> FALSE]

vars == <<row, req, intendedPaused>>

Init ==
  \* an active, scheduled monitor; mirrors monitors.Store
  \* (handlers/monitors/monitors.go): IsPaused = false, NextCheckAt = now
  /\ row = [paused |-> FALSE, scheduled |-> TRUE]
  /\ req = [s \in Slots |-> Idle]
  /\ intendedPaused = FALSE

\* -----------------------------------------------------------------------
\* Begin: the handler has loaded the row (monitors.TeamMonitor) but not yet
\* written. The loaded pause and scheduling values do not influence the write.
Begin(kind, s) ==
  /\ req[s].kind = "idle"
  /\ req' = [req EXCEPT ![s] = [kind |-> kind, loaded |-> row.paused]]
  /\ UNCHANGED <<row, intendedPaused>>

\* What each handler writes, applied to the row as it is when the single
\* UPDATE statement runs.
Apply(kind, current) ==
  CASE kind = "update" ->
         \* handlers/monitors/monitors.go Update writes settings fields and:
         \*   next_check_at = CASE WHEN is_paused THEN next_check_at ELSE now END
         \* It does not write is_paused.
         [paused    |-> current.paused,
          scheduled |-> IF current.paused THEN current.scheduled ELSE TRUE]
    [] kind = "pause" ->
         \* handlers/pauses/pauses.go Store uses a model query update to write only:
         \*   is_paused = true, next_check_at = NULL
         [paused |-> TRUE, scheduled |-> FALSE]
    [] kind = "resume" ->
         \* handlers/pauses/pauses.go Destroy uses a model query update to write only:
         \*   is_paused = false, next_check_at = now
         [paused |-> FALSE, scheduled |-> TRUE]
    [] OTHER -> current

\* BROKEN (sensitivity check): an update writes the is_paused value it loaded
\* at Begin instead of the row's current value.
Commit(s) ==
  /\ req[s].kind # "idle"
  /\ row' = IF req[s].kind = "update"
               THEN [paused    |-> req[s].loaded,
                     scheduled |-> IF req[s].loaded THEN row.scheduled ELSE TRUE]
               ELSE Apply(req[s].kind, row)
  /\ intendedPaused' =
       IF req[s].kind = "update" THEN intendedPaused ELSE row'.paused
  /\ req' = [req EXCEPT ![s] = Idle]

Next ==
  \E s \in Slots:
    \/ Begin("update", s)
    \/ Begin("pause", s)
    \/ Begin("resume", s)
    \/ Commit(s)

Spec == Init /\ [][Next]_vars

\* -----------------------------------------------------------------------
\* INVARIANT: a paused monitor is never scheduled for a check.
\* The check engine (not yet implemented) will fire on next_check_at, so
\* paused /\ scheduled would mean checking a monitor the user stopped.
PausedMeansUnscheduled == row.paused => ~row.scheduled

\* INVARIANT: a committed pause or resume is not silently reverted.
\* intendedPaused records the is_paused value of the last committed
\* pause/resume; while no newer transition has committed, the row must
\* still show it. Monitor updates do not write is_paused, so they cannot
\* undo the transition.
PauseResumeSticks == row.paused = intendedPaused
=============================================================================
