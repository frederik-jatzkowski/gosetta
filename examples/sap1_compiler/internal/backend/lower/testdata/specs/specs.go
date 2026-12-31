//go:build gosetta

package specs

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/lower/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/dominance"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/reachability"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/reachability/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func AssembleWithIndex(ctx lowermodel.Context, _ reachability.Index, blocks lean.List[machine.Fragment]) lean.Result[machine.Program, build.Diagnostics] {
	return lowermodel.Assemble(ctx, blocks)
}

func AssembleWithModelIndex(ctx lowermodel.Context, _ reachabilitymodel.Index, blocks lean.List[machine.Fragment]) lean.Result[machine.Program, build.Diagnostics] {
	return lowermodel.Assemble(ctx, blocks)
}

func AssembleWithWrongIndex(ctx lowermodel.Context, _ dominance.Index, blocks lean.List[machine.Fragment]) lean.Result[machine.Program, build.Diagnostics] {
	return lowermodel.Assemble(ctx, blocks)
}

func Alias() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[lowermodel.Context](ssa.Spec(), machine.Spec())
	program := f.For[ssa.Program]()
	return f.Pass(lowermodel.InitialContext,
		program.Call(AssembleWithIndex, program.IndexValue(reachability.Spec()), program.Child[lean.List[machine.Fragment]](ssa.Program.UseBlocks)),
		f.For[ssa.Block]().Compute(lowermodel.LowerBlock),
	)
}

func Model() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[lowermodel.Context](ssa.Spec(), machine.Spec())
	program := f.For[ssa.Program]()
	return f.Pass(lowermodel.InitialContext,
		program.Call(AssembleWithModelIndex, program.IndexValue(reachability.Spec()), program.Child[lean.List[machine.Fragment]](ssa.Program.UseBlocks)),
		f.For[ssa.Block]().Compute(lowermodel.LowerBlock),
	)
}

// want "expected"
func Unrelated() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[lowermodel.Context](ssa.Spec(), machine.Spec())
	program := f.For[ssa.Program]()
	return f.Pass(lowermodel.InitialContext,
		program.Call(AssembleWithWrongIndex, program.IndexValue(reachability.Spec()), program.Child[lean.List[machine.Fragment]](ssa.Program.UseBlocks)),
		f.For[ssa.Block]().Compute(lowermodel.LowerBlock),
	)
}
