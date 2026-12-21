//go:build gosetta

package middle

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/structured"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	f := gosetta.NewPipelineFactory(build.Types())
	return f.Pipeline(structured.Spec(), deadcode.Spec())
}
