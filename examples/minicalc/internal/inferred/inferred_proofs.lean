import examples.minicalc.internal.inferred.inferred

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred».Proofs

theorem integerLiteral : Laws.integerLiteral := by
  intro value index
  rw [walkExpr]
  rfl

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred».Proofs
