import examples.minicalc.internal.tooling.testdata.optional.pass_gen
import examples.minicalc.internal.tooling.testdata.optional.repeat.pass_gen

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/model»
open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional»

example (input : Program) : Run ⟨1⟩ input = .ok input := rfl

example :
    Run ⟨2⟩ (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk 4 none)) none)) =
    .ok (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk 17 none)) none)) := by rfl

example :
    Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/repeat».RunTracked
      ⟨2⟩ (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk 4 none)) none)) =
    .ok (.ProgramNode (.mk (.EmptyStatements (.mk none)) (.IntLit (.mk 23 none)) none), true) := by rfl
