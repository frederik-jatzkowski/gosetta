//go:build gosetta

package compiler

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/hints"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(parser.Spec(), bindings.Spec(), resolved.Spec(), hints.Spec(), typed.Spec())
}
