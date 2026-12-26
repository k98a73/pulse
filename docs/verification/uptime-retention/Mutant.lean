/-
Sensitivity variant of `Verify.lean` (not a breeze verdict for the code).
The only change: the tally loop stops one day early (`d < N - 1`, the
"off-by-one" on `!day.After(yesterday)`). The spec and the rest are the
same as in `Verify.lean`. Expected: refuted at retention `R = 0`.
-/
import LHL.Notation
import LHL.WfCheck
import LHL.WP.WPHelpers
import LHL.WP.WPSoundAndComplete
import LHL.Interp.Entry

namespace Breeze.Pulse.UptimeRetentionMutant

open LHL LHL.WP LHL.Interp

def main : Proc where
  params := []
  locals := ["d"]
  body :=
    IF ((G "hasU" ==? 0) &&? (G "hasC" ==? 0))
      (G "skip" ::= 1)
      ((IF (G "hasU" ==? 1)
          (G "from" ::= G "U")
          (G "from" ::= G "O")) ;;
       G "T" ::= (G "from" - 1) ;;
       "d" ::= G "from" ;;
       WHILE (V "d" <? (G "N" - 1))
         (G "T" ::= V "d" ;; "d" ::= V "d" + 1) ;;
       G "C" ::= (G "N" - G "R"))

def prog : Program where
  ints := ["N", "R", "hasU", "U", "hasC", "O", "skip", "from", "T", "C"]
  arrays := []
  procs := [("main", main)]
  main := "main"

def spec : Spec where
  pre := fun σ =>
    0 ≤ σ.gv "R" ∧
    (σ.gv "hasU" = 0 ∨ σ.gv "hasU" = 1) ∧
    (σ.gv "hasC" = 0 ∨ σ.gv "hasC" = 1) ∧
    (σ.gv "hasU" = 1 → σ.gv "U" ≤ σ.gv "N" - 1) ∧
    (σ.gv "hasC" = 1 → σ.gv "O" ≤ σ.gv "N")
  post := fun _ e =>
    e.state.gv "skip" = 1 ∨ e.state.gv "C" ≤ e.state.gv "T" + 1

/-- Witness: today is day 10, retention 0 days, the only check is on day 9
(yesterday). The mutant prunes it (cut at day 10) without tallying day 9. -/
theorem mutant_not_ok : ¬ Holds spec prog :=
  not_holds_of_runMain (n := 100) (hs := []) (hsz := rfl) (bad := fun e => !decide (e.state.gv "skip" = 1 ∨ e.state.gv "C" ≤ e.state.gv "T" + 1))
    (gv := vals [("N", 10), ("R", 0), ("hasU", 0), ("U", 0), ("hasC", 1), ("O", 9)])
    (contents := arrs [])
    (by simp only [spec]; decide)
    (by intro e he hp; simp only [spec] at hp; simp at he; omega)
    (by decide)

end Breeze.Pulse.UptimeRetentionMutant
