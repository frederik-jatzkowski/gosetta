//go:build gosetta

package middle

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/constfold"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	f := gosetta.NewPipelineFactory(build.Types())
	return f.Pipeline(typed.Spec(), constfold.Spec())
}
