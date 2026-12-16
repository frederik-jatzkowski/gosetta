//go:build gosetta

package mapped

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	return gosetta.NewLowerPass[Context](annotated.Spec(), second.Spec()).
		Rule[annotated.Program]().Build(second.MakeProgram).
		Child(annotated.Program.UseEntries).WithContext(enterEntries).EndBuild().EndRule().
		Rule[annotated.Declare]().Compute(lowerDeclaration).EndRule().
		Rule[annotated.Reference]().Compute(lowerReference).EndRule()
}
