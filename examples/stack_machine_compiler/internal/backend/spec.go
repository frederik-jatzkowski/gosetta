//go:build gosetta

package backend

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/lowered"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	f := gosetta.NewPipelineFactory(build.Types())
	return f.Pipeline(lowered.Spec())
}
