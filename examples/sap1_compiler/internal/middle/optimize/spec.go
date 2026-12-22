//go:build gosetta

package optimize

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/constantbranchfolding"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/constantexpressions"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/copypropagation"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/unreachableblocks"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.FixedPointPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().FixedPointFactory(build.Types()).FixedPoint(
		ssa.Spec(),
		build.Settings.MaxOptimizationIterations,
		copypropagation.Spec(),
		constantexpressions.Spec(),
		constantbranchfolding.Spec(),
		unreachableblocks.Spec(),
	)
}
