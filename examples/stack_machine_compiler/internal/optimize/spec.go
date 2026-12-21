//go:build gosetta

package optimize

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/optimize/internal/constfold"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.FixedPointPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().FixedPointFactory(build.Types()).FixedPoint(
		typed.Spec(),
		build.Settings.MaxOptimizationIterations,
		constfold.Spec(),
	)
}
