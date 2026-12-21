//go:build gosetta

package deadcode

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/deadlet"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachabilitypipeline"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.OptionalPipelineSpec[build.Settings, build.Diagnostic] {
	f := gosetta.Pipelines().OptionalFactory(build.Types())
	return f.Optional(optir.Spec(), build.Settings.ShouldEliminateDeadCode, reachabilitypipeline.Spec(), deadlet.Spec())
}
