//golean:verify:import examples.minicalc.internal.syntax.parser.spec_gen
package contract

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation"
)

//golean:verify preservesInput : ∀ program output, Validate program = .ok output → output = program
//golean:verify acceptsLiteral : ∀ text value ty empty literal span, let program := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model».Program.ProgramNode (.mk (.EmptyStatements (.mk empty)) (.IntLit (.mk text literal value ty)) span); Validate program = .ok program
func Validate(program inferredmodel.Program) lean.Result[inferredmodel.Program, build.Diagnostics] {
	return validation.Run(program)
}

//golean:abstract parser.Parse
//golean:verify parserBoundary : ∀ input, Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax/parser».Allows (Parse dependency0 input)
func Parse(input lean.ByteArray) lean.Result[syntax.Program, build.Diagnostics] {
	return parser.Parse(input)
}
