-- Model of checks.broadcastFailures: add (count++, keep the first) and the sweep's count.
structure Tally (α : Type) where
  count : Nat
  first : Option α

def Tally.add {α : Type} (t : Tally α) (e : α) : Tally α :=
  { count := t.count + 1, first := if t.count = 0 then some e else t.first }

def addAll {α : Type} : Tally α → List α → Tally α
  | t, [] => t
  | t, e :: es => addAll (t.add e) es

theorem count_eq_length {α : Type} (es : List α) (t : Tally α) :
    (addAll t es).count = t.count + es.length := by
  induction es generalizing t with
  | nil => simp [addAll]
  | cons e es ih =>
    simp only [addAll, List.length_cons]
    rw [ih]
    simp [Tally.add]
    omega

theorem first_kept {α : Type} (es : List α) (t : Tally α) (h : t.count ≠ 0) :
    (addAll t es).first = t.first := by
  induction es generalizing t with
  | nil => simp [addAll]
  | cons e es ih =>
    simp only [addAll]
    rw [ih (t.add e) (by simp [Tally.add])]
    simp [Tally.add, h]

theorem first_is_head {α : Type} (e : α) (es : List α) :
    (addAll (Tally.mk 0 none) (e :: es)).first = some e := by
  simp only [addAll]
  rw [first_kept es _ (by simp [Tally.add])]
  simp [Tally.add]

theorem no_failure_no_error {α : Type} : (addAll (Tally.mk 0 (none : Option α)) []).count = 0 := by
  simp [addAll]
