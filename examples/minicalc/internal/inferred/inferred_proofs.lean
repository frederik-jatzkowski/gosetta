import examples.minicalc.internal.inferred.pass_gen

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred».Proofs

open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred»

theorem integerLiteral (text span value index) :
    runExpr index 0 (.IntLit (.mk text span value)) = .ok (.IntLit (.mk text span value 1), 2) := by
  rfl

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred».Proofs
