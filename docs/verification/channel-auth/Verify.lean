/-
Breeze encoding: `routes/channels.go` team-channel authorization, reduced to integer team ids.
-/
import LHL.Notation
import LHL.WfCheck
import LHL.WP.WPHelpers
import LHL.WP.WPSoundAndComplete
import LHL.Interp.Entry

namespace Breeze.ChannelAuth

open LHL LHL.WP LHL.Interp

/-! ## Encoding

`authorize` returns 1 when the requested team equals the user's team and 0 otherwise. -/

def authorize : Proc where
  params := ["userTeam", "team"]
  locals := []
  body :=
    IF (V "userTeam" ==? V "team")
      (RETURN 1)
      (RETURN 0)

def main : Proc where
  params := []
  locals := ["t"]
  body :=
    "t" ::= CALL "authorize" [G "u", G "q"] ;;
    G "r" ::= V "t"

def prog : Program where
  ints := ["u", "q", "r"]
  arrays := []
  procs := [("main", main), ("authorize", authorize)]
  main := "main"

example : checkProgram prog = true := by decide

/-! ## Specification

"A requested team is authorized exactly when it is the user's own team." -/

def spec : Spec where
  pre := fun _ => True
  post := fun σ e =>
    (e.state.gv "r" = 1 ↔ σ.gv "q" = σ.gv "u") ∧ (e.state.gv "r" = 0 ∨ e.state.gv "r" = 1)

/-! ## Checks against the tests -/

def input (u q : Int) : State :=
  mkEntry prog (vals [("u", u), ("q", q)]) (arrs [])

def result (u q : Int) : Option Int :=
  match runMain prog 100 (input u q) [] with
  | .done (.ok e, _) => some (e.state.gv "r")
  | _ => none

example : result 7 7 = some 1 := by decide
example : result 7 8 = some 0 := by decide
example : spec.post (input 7 7) (.ok ((input 7 7).updGVar "r" 1)) := by
  simp only [spec]; decide
example : ¬ spec.post (input 7 8) (.ok ((input 7 8).updGVar "r" 1)) := by
  simp only [spec]; decide

/-! ## Proof: contract first, then the body -/

/-- `authorize` returns 1 exactly when its two arguments are equal, and 0 otherwise. -/
def authorizeSpec : Contract :=
  .returning (fun _ => True) fun i v γ' =>
    γ' = i.1 ∧ v = (if i.2.headD 0 = i.2.tail.headD 0 then 1 else 0)

def specs : List (PName × Contract) := [("authorize", authorizeSpec)]

theorem body_authorize : ProcWp (specContracts prog.table specs) authorizeSpec prog.table "authorize" := by
  refine ⟨authorize, rfl, fun ⟨γ, vs⟩ hlen _ => ?_⟩
  match vs, hlen with
  | [a, b], _ =>
    simp only [authorize, authorizeSpec]
    wp_if h
    · wp_steps; wp_arith
    · wp_steps; wp_arith

theorem bodies (p : PName) (s : Contract) (hs : specOf specs p = some s) :
    ProcWp (specContracts prog.table specs) s prog.table p := by
  simp only [specs, specOf] at hs
  split at hs
  · cases hs; subst_vars; exact body_authorize
  · cases hs

/-! ## The final theorem -/

theorem authorize_ok : Holds spec prog := by
  refine holds_of_specs (specs := specs) bodies ⟨_, rfl, fun σ₀ _ _ => ?_⟩
  simp only [main]
  wp_call
  case post =>
    intro v γ' ⟨hγ, hv⟩
    wp_steps
    wp_eval at *
    subst_vars
    simp only [spec]
    by_cases h : σ₀.glob.vars { name := "u" } = σ₀.glob.vars { name := "q" }
    · simp [h, eq_comm, Exit.state, State.gv, State.updGVar, State.updLocal, Lib.upd_same]
    · simp [h, Exit.state, State.gv, State.updGVar, State.updLocal, Lib.upd_same]
      exact fun e => h e.symm

end Breeze.ChannelAuth
