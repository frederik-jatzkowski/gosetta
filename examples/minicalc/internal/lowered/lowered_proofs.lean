import examples.minicalc.internal.lowered.lowered

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered».Proofs

theorem lowerIntegerLiteral : Laws.lowerIntegerLiteral := by
  intro value typ suffix
  rw [lowerExpr]
  rfl

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered».Proofs
