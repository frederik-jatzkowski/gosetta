import examples.minicalc.internal.inferred.pass_gen

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred».Proofs

open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred»

theorem integerLiteral (value span index) :
    runExpr index 0 (.IntLit (.mk value span)) = .ok (.IntLit (.mk value span 1), 2) := by
  rfl

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred».Proofs
