//go:build gosetta

package mapped

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.NewLowerPassFactory[Context, CompileError](annotated.Spec(), second.Spec())
	program := f.For[annotated.Program]()
	declare := f.For[annotated.Declare]()
	reference := f.For[annotated.Reference]()
	return f.Pass(
		program.Build(second.MakeProgram, program.WithContext(program.Child[lean.List[second.Entry]](annotated.Program.UseEntries), enterEntries)),
		declare.Compute(lowerDeclaration),
		reference.Compute(lowerReference),
	)
}
