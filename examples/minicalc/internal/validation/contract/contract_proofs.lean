import «examples».«minicalc».«internal».«validation».«contract».«contract»

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation/contract».Proofs

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation»

theorem preservesInput : Laws.preservesInput := by
  intro program output h
  change Run program = .ok output at h
  unfold Run at h
  dsimp only at h
  split at h
  · cases h
  · cases h
    rfl

theorem acceptsLiteral : Laws.acceptsLiteral := by
  intro text value ty empty literal span
  simp [Validate, Run, validateProgram, validateStatements, validateExpr]

theorem parserBoundary : Laws.parserBoundary := by
  intro diagnosticStage input errors failed
  exact diagnosticStage input errors failed

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation/contract».Proofs
