//go:build gosetta

package compiler

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/frontend"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(frontend.Spec(), semantics.Spec(), middle.Spec(), backend.Spec())
}
