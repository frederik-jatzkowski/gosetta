import examples.minicalc.internal.lowered.pass_gen

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered».Proofs

open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered»

theorem lowerIntegerLiteral (value typ) :
    lowerExpr .mk (.IntLit (.mk value typ)) =
      .ok [.Push (.mk value)] := by
  rfl

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered».Proofs
