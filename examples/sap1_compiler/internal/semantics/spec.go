//go:build gosetta

package semantics

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(bindings.Spec(), resolved.Spec(), numbered.Spec(), hints.Spec(), typed.Spec())
}
