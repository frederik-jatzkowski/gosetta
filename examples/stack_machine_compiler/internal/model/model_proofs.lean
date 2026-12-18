import examples.stack_machine_compiler.internal.model.model

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/model».Proofs

theorem typeErrorStopsCompilation : Laws.typeErrorStopsCompilation := by
  intro typing lowering folding program failure failed
  unfold CompileAST
  rw [failed]
  rfl

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/model».Proofs
