import examples.minicalc.internal.lowered.pass_gen

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered».Proofs

open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered»

theorem lowerIntegerLiteral (value) :
    lowerExpr .mk (.Literal (.mk value)) =
      .ok [.Push (.mk value)] := by
  rfl

theorem lowerNoop : lowerStmt .mk (.Noop .mk) = .ok [] := by
  rfl

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered».Proofs
