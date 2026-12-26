/-
Breeze run: `checks/uptime.go` `RollUpAndPrune` (retention rule).
Entry: the procedure as a whole, with the retention window `R` as an input.
-/
import LHL.Notation
import LHL.WfCheck
import LHL.WP.WPHelpers
import LHL.WP.WPSoundAndComplete
import LHL.Interp.Entry

namespace Breeze.Pulse.UptimeRetention

open LHL LHL.WP LHL.Interp

/-! ## Encoding

Times are replaced by UTC day indices (integers). `utcMidnight` is then
the identity on days, and `checked_at < midnight(D)` is `day < D`.

Inputs (globals):
- `N`: day index of `now` (UTC).
- `R`: retention window in days; the code uses 90, the model takes any `R ≥ 0`.
- `hasU`, `U`: whether `uptime_daily` is non-empty, and its latest tallied day (`max(date)`).
- `hasC`, `O`: whether `checks` is non-empty, and its oldest day (`min(checked_at)`).

Outputs: `skip` (the function returned early), `from` (first day tallied),
`T` (last day tallied), `C` (prune cutoff day: checks with day `< C` are deleted).

`firstDayToTally` chooses `from` as `U` if present, else `O`; if both are
absent the function returns early (`skip`). The tally loop
`for day := from; !day.After(yesterday)` is a `WHILE d ≤ N-1` that tallies
day `d` (writes `T := d`). The prune cutoff `utcMidnight(now - 90d)` is `N - R`. -/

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
       WHILE (V "d" <=? (G "N" - 1))
         (G "T" ::= V "d" ;; "d" ::= V "d" + 1) ;;
       G "C" ::= (G "N" - G "R"))

def prog : Program where
  ints := ["N", "R", "hasU", "U", "hasC", "O", "skip", "from", "T", "C"]
  arrays := []
  procs := [("main", main)]
  main := "main"

example : checkProgram prog = true := by decide

/-! ## Specification

Informal: "Tally every day since the last tallied day through yesterday,
then delete checks older than the retention window. No check is deleted
uncounted." A check is deleted when its day is below `C`. The days a run
deletes are the days `< C`; a day below `from` was tallied by an earlier
run (the code's assumption, not modeled here). Every other day `d` with
`from ≤ d < C` must have been tallied, that is `d ≤ T`. For integers this
is `C ≤ T + 1`. -/

def spec : Spec where
  pre := fun σ =>
    0 ≤ σ.gv "R" ∧
    (σ.gv "hasU" = 0 ∨ σ.gv "hasU" = 1) ∧
    (σ.gv "hasC" = 0 ∨ σ.gv "hasC" = 1) ∧
    (σ.gv "hasU" = 1 → σ.gv "U" ≤ σ.gv "N" - 1) ∧
    (σ.gv "hasC" = 1 → σ.gv "O" ≤ σ.gv "N")
  post := fun _ e =>
    e.state.gv "skip" = 1 ∨ e.state.gv "C" ≤ e.state.gv "T" + 1

/-! ## Checks against the tests

Each case gives the expected `(C, T)` or `skip`, and the rejection
examples show `post` refuses a plausible wrong output. -/

def input (N R hasU U hasC O : Int) : State :=
  mkEntry prog
    (vals [("N", N), ("R", R), ("hasU", hasU), ("U", U), ("hasC", hasC), ("O", O)])
    (arrs [])

/-- `(C, T)` after running `main` from `input …`, or `none` on a fault. -/
def result (N R hasU U hasC O : Int) : Option (Int × Int) :=
  match runMain prog 1000 (input N R hasU U hasC O) [] with
  | .done (.ok e, _) => some (e.state.gv "C", e.state.gv "T")
  | _ => none

example : result 10 90 0 0 1 5 = some (-80, 9) := by decide
example : result 10 0 0 0 1 9 = some (10, 9) := by decide
example : result 10 0 1 8 0 0 = some (10, 9) := by decide
example : result 10 0 0 0 0 0 = some (0, 0) := by decide
example : spec.post (input 10 90 0 0 1 5)
    (.ok (((input 10 90 0 0 1 5).updGVar "T" 9).updGVar "C" (-80))) := by
  simp only [spec]; decide
example : spec.post (input 10 0 0 0 1 9)
    (.ok (((input 10 0 0 0 1 9).updGVar "T" 9).updGVar "C" 10)) := by
  simp only [spec]; decide
example : ¬ spec.post (input 10 0 0 0 1 9)
    (.ok (((input 10 0 0 0 1 9).updGVar "T" 8).updGVar "C" 10)) := by
  simp only [spec]; decide
example : spec.post (input 10 0 0 0 0 0)
    (.ok (((input 10 0 0 0 0 0).updGVar "skip" 1))) := by
  simp only [spec]; decide

/-! ## Proof

Loop invariant, with the frame: `N` and `R` keep their entry values
`N0`, `R0`; `d ≤ N` and `T + 1 = d`. It holds at entry (`d = from`,
`T = from - 1`, and `from ≤ N` by `pre`), is kept by the body (`T := d`,
`d := d + 1`), and at exit `d > N - 1` gives `d = N`, hence
`C = N - R ≤ N = T + 1` since `R ≥ 0`. -/

def inv (N R : Int) (τ : State) : Prop :=
  τ.gv "N" = N ∧ τ.gv "R" = R ∧ τ.lv "d" ≤ τ.gv "N" ∧ τ.gv "T" + 1 = τ.lv "d"

theorem rollup_ok : Holds spec prog := by
  refine holds_of_specs (specs := []) (fun p s hs => by simp [specOf] at hs)
    ⟨_, rfl, fun σ₀ _ hpre => ?_⟩
  simp only [spec, gv_def] at hpre
  obtain ⟨hR, hU01, hC01, hUle, hCle⟩ := hpre
  obtain ⟨N0, hN0⟩ : ∃ n : Int, σ₀.glob.vars "N" = n := ⟨_, rfl⟩
  obtain ⟨R0, hR0⟩ : ∃ n : Int, σ₀.glob.vars "R" = n := ⟨_, rfl⟩
  simp only [main]
  wp_if hskip
  · wp_steps
    simp only [spec, gv_def]
    first | (left; rfl) | (left; simp) | (left; decide)
  · wp_if hu
    · have hUN := hUle hu
      wp_steps
      wp_while (inv N0 R0)
      case init =>
        simp only [inv, lv_def, gv_def]; wp_eval
        omega
      case guard => intro τ _; wp_eval
      case body =>
        rintro τ ⟨h1, h2, hd, hT⟩ hg
        simp only [lv_def, gv_def] at h1 h2 hd hT
        wp_eval at hg
        wp_steps
        unfold inv
        wp_eval
        omega
      case exit =>
        rintro τ ⟨h1, h2, hd, hT⟩ hg
        simp only [lv_def, gv_def] at h1 h2 hd hT
        wp_eval at hg
        wp_steps
        simp only [spec, gv_def]
        right
        wp_eval
        omega
    · have hC1 : σ₀.gv "hasC" = 1 := by
        simp only [gv_def] at *
        omega
      have hON := hCle hC1
      wp_steps
      wp_while (inv N0 R0)
      case init =>
        simp only [inv, lv_def, gv_def]; wp_eval
        omega
      case guard => intro τ _; wp_eval
      case body =>
        rintro τ ⟨h1, h2, hd, hT⟩ hg
        simp only [lv_def, gv_def] at h1 h2 hd hT
        wp_eval at hg
        wp_steps
        unfold inv
        wp_eval
        omega
      case exit =>
        rintro τ ⟨h1, h2, hd, hT⟩ hg
        simp only [lv_def, gv_def] at h1 h2 hd hT
        wp_eval at hg
        wp_steps
        simp only [spec, gv_def]
        right
        wp_eval
        omega

end Breeze.Pulse.UptimeRetention
