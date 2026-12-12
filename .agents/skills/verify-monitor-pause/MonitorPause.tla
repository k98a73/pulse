---- MODULE MonitorPause ----
\* Model of the pause/resume/update lifecycle of one row of the monitors
\* table. Every handler that touches the row does:
\*
\*   1. monitors.TeamMonitor / model.FromRoute -- SELECT the row (Begin here)
\*   2. mutate the local models.Monitor value
\*   3. model.Save -- UPDATE every column of the row (Commit here)
\*
\* The SELECT and the UPDATE are separate TLC steps because they are
\* separate SQL statements in the Go code and another web request can
\* commit in between.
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
\* idle request slot; same record shape as an in-flight request so TLC can
\* compare values. kind = "idle" means the slot is free.
Idle == [kind |-> "idle", local |-> [paused |-> FALSE, scheduled |-> FALSE]]

vars == <<row, req, intendedPaused>>

Init ==
  \* an active, scheduled monitor; mirrors monitors.Store
  \* (handlers/monitors/monitors.go): IsPaused = false, NextCheckAt = now
  /\ row = [paused |-> FALSE, scheduled |-> TRUE]
  /\ req = [s \in Slots |-> Idle]
  /\ intendedPaused = FALSE

\* -----------------------------------------------------------------------
\* Begin: the handler has loaded the row (monitors.TeamMonitor) but not yet
\* saved. req[s].local is the handler's private copy of the row.
Begin(kind, s) ==
  /\ req[s].kind = "idle"
  /\ req' = [req EXCEPT ![s] = [kind |-> kind, local |-> row]]
  /\ UNCHANGED <<row, intendedPaused>>

\* What model.Save writes for each handler, applied to the handler's
\* stale local copy.
Apply(kind, local) ==
  CASE kind = "update" ->
         \* handlers/monitors/monitors.go Update:
         \*   if !monitor.IsPaused { monitor.NextCheckAt = &now }
         \* then model.Save writes every column, including the stale
         \* IsPaused the handler loaded.
         [paused    |-> local.paused,
          scheduled |-> IF local.paused THEN local.scheduled ELSE TRUE]
    [] kind = "pause" ->
         \* handlers/pauses/pauses.go Store:
         \*   monitor.IsPaused = true;  monitor.NextCheckAt = nil
         [paused |-> TRUE, scheduled |-> FALSE]
    [] kind = "resume" ->
         \* handlers/pauses/pauses.go Destroy:
         \*   monitor.IsPaused = false; monitor.NextCheckAt = &now
         [paused |-> FALSE, scheduled |-> TRUE]
    [] OTHER -> local

Commit(s) ==
  /\ req[s].kind # "idle"
  /\ row' = Apply(req[s].kind, req[s].local)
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
\* still show it. An Update that loaded the row before that transition
\* commits its stale IsPaused and undoes it.
PauseResumeSticks == row.paused = intendedPaused
=============================================================================
