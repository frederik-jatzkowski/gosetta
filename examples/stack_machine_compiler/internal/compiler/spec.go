//go:build gosetta

package compiler

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/backend"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/middle"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	f := gosetta.Pipelines().PipelineFactory(build.Types())
	return f.Pipeline(frontend.Spec(), middle.Spec(), backend.Spec())
}
