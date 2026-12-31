import examples.minicalc.internal.inferred.inferred

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred».Proofs

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred»

theorem integerLiteral (text span value index) :
    walkExpr (.IntLit (.mk text span value)) ⟨0, none, false, index⟩ =
      ⟨.IntLit (.mk text span value 1), ⟨2, none, false, index⟩⟩ := by
  rw [walkExpr.eq_def]
  rfl

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred».Proofs
