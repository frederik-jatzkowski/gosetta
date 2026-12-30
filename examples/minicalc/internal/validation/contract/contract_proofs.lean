import «examples».«minicalc».«internal».«validation».«contract».«contract»

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation/contract».Proofs

open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation»

theorem preservesInput : Laws.preservesInput := by
  intro dependency program output h
  change dependency.operation program = .ok output at h
  rw [dependency.matchesModel program] at h
  unfold Run at h
  cases hc : checkProgram program with
  | error e =>
    rw [hc] at h
    change Except.error e = Except.ok output at h
    cases h
  | ok value =>
    rw [hc] at h
    change Except.ok program = Except.ok output at h
    cases h
    rfl

theorem acceptsLiteral : Laws.acceptsLiteral := by
  intro dependency text value ty empty literal span
  dsimp only
  unfold Validate
  rw [dependency.matchesModel]
  rfl

theorem definitionsBoundary : Laws.definitionsBoundary := by
  intro dependency program
  exact dependency.preservesInput program

theorem parserBoundary : Laws.parserBoundary := by
  intro dependency input
  exact dependency.diagnosticStage input

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation/contract».Proofs
