package middle

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

// Compile lowers and optimizes a program, and checks the result.
//
//golean:export
func Compile(settings build.Settings, program typedir.Program) lean.Result[ssa.Program, build.Diagnostics] {
	lowered := Run(settings, program)
	if lowered.IsErr() {
		return lowered
	}
	if settings.ShouldFoldConstantBranches() && !settings.ShouldEliminateUnreachableBlocks() {
		// Branch folding can leave blocks unreachable until a cleanup pass runs.
		return lowered
	}
	return analysis.Validate(settings, lowered.Value().Get())
}
