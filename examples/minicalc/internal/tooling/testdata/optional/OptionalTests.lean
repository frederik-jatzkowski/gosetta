import examples.minicalc.internal.tooling.testdata.optional.optional
import examples.minicalc.internal.tooling.testdata.optional.repeat.repeat

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered/model»
open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional»

example (input : Program) : Run ⟨1⟩ input = .ok input := rfl

example :
    Run ⟨2⟩ (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk [] none 4)) none)) =
    .ok (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk [] none 17)) none)) := by
  cbv

example :
    GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/repeat».RunTracked
      ⟨2⟩ (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk [] none 4)) none)) =
    .ok ⟨.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk [] none 23)) none), true⟩ := by
  cbv

/-- A limit of zero runs no stage. -/
example (input : Program) :
    GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/repeat».RunTracked ⟨0⟩ input =
    .ok ⟨input, false⟩ := rfl

/-- A failure in the second round stops the fixed point. -/
example :
    (GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/repeat».RunTracked
      ⟨2⟩ (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk [] none 99)) none))).toOption = none := by
  cbv
