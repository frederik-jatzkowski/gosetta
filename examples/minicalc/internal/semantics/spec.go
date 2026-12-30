//go:build gosetta

package semantics

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/semantics/resolve"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/semantics/types"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	f := gosetta.Pipelines().PipelineFactory(build.Types())
	return f.Pipeline(resolve.Spec(), numbered.Spec(), types.Spec(), validation.Spec())
}
