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
		f.For[ssa.Parameter]().Call(lowermodel.Unreachable),
		f.For[ssa.Edge]().Call(lowermodel.Unreachable),
		f.For[ssa.Halt]().Call(lowermodel.Unreachable),
		f.For[ssa.Jump]().Call(lowermodel.Unreachable),
		f.For[ssa.Branch]().Call(lowermodel.Unreachable),
		f.For[ssa.CompareBranch]().Call(lowermodel.Unreachable),
		f.For[ssa.Literal]().Call(lowermodel.Unreachable),
		f.For[ssa.StaticLiteral]().Call(lowermodel.Unreachable),
		f.For[ssa.Copy]().Call(lowermodel.Unreachable),
		f.For[ssa.Binary]().Call(lowermodel.Unreachable),
		f.For[ssa.Not]().Call(lowermodel.Unreachable),
		f.For[ssa.Output]().Call(lowermodel.Unreachable),
	)
}
