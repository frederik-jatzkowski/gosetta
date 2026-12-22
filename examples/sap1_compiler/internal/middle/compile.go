//go:build !gosettagen

package middle

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

func Compile(settings build.Settings, program typedir.Program) lean.Result[ssa.Program, build.Diagnostics] {
	lowered := Run(settings, program)
	if failure := lowered.Error(); failure.IsSome() {
		return lean.Err[ssa.Program](failure.UnwrapOr(build.Diagnostics{}))
	}
	if settings.ShouldFoldConstantBranches() && !settings.ShouldEliminateUnreachableBlocks() {
		// Branch folding can leave blocks unreachable until a cleanup pass runs.
		return lowered
	}
	return analysis.Validate(settings, lowered.Value().UnwrapOr(ssa.Program{}))
}
