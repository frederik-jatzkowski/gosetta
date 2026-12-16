//go:build gosetta

package spliced

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	return gosetta.NewLowerPass[struct{}](annotated.Spec(), second.Spec()).
		Rule[annotated.Program]().Build(second.MakeProgram).Sequence().
		Child(annotated.Program.UseEntries).EndSequence().EndBuild().EndRule().
		Rule[annotated.Declare]().Sequence().Emit(emitDeclaration).EndSequence().EndRule().
		Rule[annotated.Reference]().Sequence().Emit(emitReference).Emit(emitReference).EndSequence().EndRule()
}
