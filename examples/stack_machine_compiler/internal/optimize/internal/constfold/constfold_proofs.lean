import examples.stack_machine_compiler.internal.optimize.internal.constfold.pass_gen

namespace Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/optimize/internal/constfold».Proofs

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/model»
open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/optimize/internal/constfold/model»

private abbrev Value := Sum Int Bool

private def bytes (op : Int → Int → Value) : Option Value → Option Value → Option Value
  | some (.inl left), some (.inl right) => some (op left right)
  | _, _ => none

private def bools (op : Bool → Bool → Bool) : Option Value → Option Value → Option Value
  | some (.inr left), some (.inr right) => some (.inr (op left right))
  | _, _ => none

private def evaluate : Expr → Option Value
  | .IntLit (.mk _ _ value _) => some (.inl (value.toInt % 256))
  | .TrueLit _ => some (.inr true)
  | .FalseLit _ => some (.inr false)
  | .AddExpr (.mk l r _ _) => bytes (fun a b => .inl ((a + b) % 256)) (evaluate l) (evaluate r)
  | .SubExpr (.mk l r _ _) => bytes (fun a b => .inl ((a - b) % 256)) (evaluate l) (evaluate r)
  | .EqExpr (.mk l r _ _) => bytes (fun a b => .inr (a == b)) (evaluate l) (evaluate r)
  | .LtExpr (.mk l r _ _) => bytes (fun a b => .inr (decide (a < b))) (evaluate l) (evaluate r)
  | .AndExpr (.mk l r _ _) => bools (· && ·) (evaluate l) (evaluate r)
  | .NotExpr (.mk value _ _) =>
    (evaluate value).bind fun
      | .inr value => some (.inr (!value))
      | .inl _ => none

private theorem byteLiteral_spec (expr : Expr) (valid : 0 ≤ byteLiteral expr) :
    (byteLiteral expr).toInt ≤ 255 ∧ evaluate expr = some (.inl (byteLiteral expr).toInt) := by
  cases expr <;> try (simp [byteLiteral] at valid <;> done)
  rename_i lit
  cases lit with
  | mk text span value ty =>
    by_cases low : 0 ≤ value
    · by_cases high : value ≤ 255
      · have lo : 0 ≤ value.toInt := by simpa [Int64.le_iff_toInt_le] using low
        have hi : value.toInt ≤ 255 := by simpa [Int64.le_iff_toInt_le] using high
        have reduced : value.toInt % 256 = value.toInt := Int.emod_eq_of_lt lo (by omega)
        simp [byteLiteral, low, high, hi, evaluate, reduced]
      · simp [byteLiteral, low, high] at valid
    · simp [byteLiteral, low] at valid

private theorem foldPreserves (expr replacement : Expr) (hit : FoldExpr expr = some replacement) :
    evaluate replacement = evaluate expr := by
  cases expr <;> try (simp [FoldExpr] at hit <;> done)
  rename_i addition
  cases addition with
  | mk left right span ty =>
    simp only [FoldExpr, AddExpr.«field:Left», AddExpr.«field:Right»] at hit
    by_cases hl : byteLiteral left < 0
    · simp [hl] at hit
    by_cases hr : byteLiteral right < 0
    · simp [hl, hr] at hit
    have leftNonneg : 0 ≤ (byteLiteral left).toInt := by
      simpa [Int64.lt_iff_toInt_lt] using hl
    have rightNonneg : 0 ≤ (byteLiteral right).toInt := by
      simpa [Int64.lt_iff_toInt_lt] using hr
    obtain ⟨leftBound, leftEval⟩ := byteLiteral_spec left (by
      simpa [Int64.le_iff_toInt_le] using leftNonneg)
    obtain ⟨rightBound, rightEval⟩ := byteLiteral_spec right (by
      simpa [Int64.le_iff_toInt_le] using rightNonneg)
    have sumExact :
        (byteLiteral left + byteLiteral right).toInt =
          (byteLiteral left).toInt + (byteLiteral right).toInt := by
      rw [Int64.toInt_add, Int.bmod_eq_of_le]
      all_goals omega
    by_cases wraps : 255 < byteLiteral left + byteLiteral right
    · have above : 255 < (byteLiteral left).toInt + (byteLiteral right).toInt := by
        simpa [Int64.lt_iff_toInt_lt, sumExact] using wraps
      simp [hl, hr, wraps, byteExpr] at hit
      subst replacement
      simp only [evaluate, leftEval, rightEval, bytes, Option.some.injEq, Sum.inl.injEq]
      rw [Int64.toInt_sub, sumExact, show (256 : Int64).toInt = 256 from rfl, Int.bmod_eq_of_le]
      all_goals omega
    · simp [hl, hr, wraps, byteExpr] at hit
      subst replacement
      simp [evaluate, leftEval, rightEval, bytes, sumExact]

private theorem inheritSpanPreserves (replacement original : Expr) :
    evaluate (inheritSpanExpr replacement original) = evaluate replacement := by
  unfold inheritSpanExpr
  split <;> simp only [evaluate]

theorem topDownPreserves (expr : Expr) : evaluate (topDownExpr expr).1 = evaluate expr := by
  cases expr <;> rename_i payload <;> cases payload
  all_goals
    simp only [topDownExpr]
    split
    · rw [inheritSpanPreserves]
      exact foldPreserves _ _ ‹_›
    · simp only [evaluate]
      try rw [topDownPreserves]
      try rw [topDownPreserves]
termination_by sizeOf expr

theorem bottomUpPreserves (expr : Expr) : evaluate (bottomUpExpr expr).1 = evaluate expr := by
  cases expr <;> rename_i payload <;> cases payload
  all_goals
    simp only [bottomUpExpr]
    split
    · rw [inheritSpanPreserves, foldPreserves _ _ ‹_›] <;> simp only [evaluate]
      try rw [bottomUpPreserves]
      try rw [bottomUpPreserves]
    · simp only [evaluate]
      try rw [bottomUpPreserves]
      try rw [bottomUpPreserves]
termination_by sizeOf expr

private def evaluateProgram : Program → Option Value
  | .ProgramNode (.mk expr _) => evaluate expr

theorem topDownProgramPreserves (program : Program) :
    evaluateProgram (topDownProgram program).1 = evaluateProgram program := by
  cases program
  rename_i payload
  cases payload
  exact topDownPreserves _

theorem bottomUpProgramPreserves (program : Program) :
    evaluateProgram (bottomUpProgram program).1 = evaluateProgram program := by
  cases program
  rename_i payload
  cases payload
  exact bottomUpPreserves _

end Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/optimize/internal/constfold».Proofs
