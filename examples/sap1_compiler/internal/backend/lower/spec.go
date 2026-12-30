//go:build gosetta

package lower

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/lower/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[lowermodel.Context](ssa.Spec(), machine.Spec())
	program := f.For[ssa.Program]()
	return f.Pass(lowermodel.InitialContext,
		program.Call(lowermodel.Assemble, program.Child[lean.List[machine.Fragment]](ssa.Program.UseBlocks)),
		f.For[ssa.Block]().Compute(lowermodel.LowerBlock),
	)
}
