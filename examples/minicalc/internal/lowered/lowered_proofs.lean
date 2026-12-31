import examples.minicalc.internal.lowered.lowered

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered».Proofs

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered»

/-! The driver prepends the operations of a node to those that follow it. -/

theorem lowerIntegerLiteral (value following) :
    lowerExpr (.Literal (.mk value)) following .mk =
      .ok (.Push (.mk value) :: following) := by
  rw [lowerExpr.eq_def]
  rfl

theorem lowerNoop (following) : lowerStmt (.Noop .mk) following .mk = .ok following := by
  rfl

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered».Proofs
