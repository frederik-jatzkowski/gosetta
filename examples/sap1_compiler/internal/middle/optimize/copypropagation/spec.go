//go:build gosetta

package copypropagation

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/copypropagation/internal/propagate"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.OptionalPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().OptionalFactory(build.Types()).Optional(
		ssa.Spec(),
		build.Settings.ShouldPropagateCopies,
		propagate.Spec(),
	)
}
