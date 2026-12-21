//go:build gosetta

package compiler

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/backend"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/frontend"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/middle"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/semantics"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	f := gosetta.Pipelines().PipelineFactory(build.Types())
	return f.Pipeline(frontend.Spec(), semantics.Spec(), middle.Spec(), backend.Spec())
}
