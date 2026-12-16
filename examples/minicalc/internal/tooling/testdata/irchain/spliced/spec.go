//go:build gosetta

package spliced

import (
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
		program.Build(makeProgram, program.Sequence(program.Splice[second.Entry](annotated.Program.UseEntries))),
		declare.Sequence(declare.Emit(emitDeclaration)),
		reference.Sequence(reference.Emit(emitReference), reference.Emit(emitReference)),
	)
}
