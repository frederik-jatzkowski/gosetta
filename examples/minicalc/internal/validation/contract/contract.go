//golean:verify:import examples.minicalc.internal.validation.pass_gen
//golean:verify:import examples.minicalc.internal.symbols.pass_gen
//golean:verify:import examples.minicalc.internal.syntax.parser.spec_gen
package contract

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation"
)

//golean:abstract validation.Run
//golean:verify preservesInput : ∀ program output, Validate dependency0 program = .ok output → output = program
//golean:verify acceptsLiteral : ∀ text value ty empty literal span, let program := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model».Program.ProgramNode (.mk (.EmptyStatements (.mk empty)) (.IntLit (.mk text literal value ty)) span); Validate dependency0 program = .ok program
func Validate(program inferredmodel.Program) lean.Result[inferredmodel.Program, build.Diagnostics] {
	return validation.Run(program)
}

//golean:abstract symbols.Run
//golean:verify definitionsBoundary : ∀ program, Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols».Allows program (program, Definitions dependency0 program)
func Definitions(program syntax.Program) lean.Result[symbolsmodel.DefTable, build.Diagnostics] {
	return symbols.Run(program)
}

//golean:abstract parser.Parse
//golean:verify parserBoundary : ∀ input, Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax/parser».Allows (Parse dependency0 input)
func Parse(input lean.ByteArray) lean.Result[syntax.Program, build.Diagnostics] {
	return parser.Parse(input)
}
