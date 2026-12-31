import examples.minicalc.internal.tooling.testdata.optional.pass_gen
import examples.minicalc.internal.tooling.testdata.optional.repeat.pass_gen

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered/model»
open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional»

example (input : Program) : Run ⟨1⟩ input = .ok input := rfl

example :
    Run ⟨2⟩ (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk [] none 4)) none)) =
    .ok (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk [] none 17)) none)) := by
  cbv

example :
    Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/repeat».RunTracked
      ⟨2⟩ (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk [] none 4)) none)) =
    .ok (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk [] none 23)) none), true) := by
  cbv
