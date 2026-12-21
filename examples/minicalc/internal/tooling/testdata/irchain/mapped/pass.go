//go:build gosetta

package mapped

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/mapped/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[mappedmodel.Context](annotated.Spec(), second.Spec())
	program := f.For[annotatedmodel.Program]()
	declare := f.For[annotatedmodel.Declare]()
	reference := f.For[annotatedmodel.Reference]()
	return f.Pass(mappedmodel.InitialContext,
		program.Build(second.MakeProgram, program.WithContext(program.Child[lean.List[second.Entry]](annotatedmodel.Program.UseEntries), mappedmodel.EnterEntries)),
		declare.Compute(mappedmodel.LowerDeclaration),
		reference.Compute(mappedmodel.LowerReference),
	)
}
