import examples.minicalc.internal.tooling.testdata.optional.pass_gen

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/model»
open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional»

example (input : Program) : Run ⟨1⟩ input = .ok input := rfl

example :
    Run ⟨2⟩ (.ProgramNode (.mk (.EmptyStatements (.mk)) (.IntLit (.mk 4)))) =
    .ok (.ProgramNode (.mk (.EmptyStatements (.mk)) (.IntLit (.mk 17)))) := by rfl
