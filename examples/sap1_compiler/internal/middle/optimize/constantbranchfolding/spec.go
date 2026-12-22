//go:build gosetta

package constantbranchfolding

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/constantbranchfolding/internal/fold"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.OptionalPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().OptionalFactory(build.Types()).Optional(
		ssa.Spec(),
		build.Settings.ShouldFoldConstantBranches,
		fold.Spec(),
	)
}
