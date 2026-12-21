//go:build gosetta

package spliced

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/spliced/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[splicedmodel.Context](annotated.Spec(), second.Spec())
	program := f.For[annotatedmodel.Program]()
	declare := f.For[annotatedmodel.Declare]()
	reference := f.For[annotatedmodel.Reference]()
	return f.Pass(splicedmodel.InitialContext,
		program.Build(splicedmodel.MakeProgram, program.Sequence(program.Splice[second.Entry](annotatedmodel.Program.UseEntries))),
		declare.Sequence(declare.Emit(splicedmodel.EmitDeclaration)),
		reference.Sequence(reference.Emit(splicedmodel.EmitReference), reference.Emit(splicedmodel.EmitReference)),
	)
}
