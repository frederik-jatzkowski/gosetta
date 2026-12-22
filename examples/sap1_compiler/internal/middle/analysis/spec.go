//go:build gosetta

package analysis

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/dominance"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/project"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AnalysisPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().AnalysisFactory(build.Types()).Analysis(project.Spec(), dominance.Spec())
}
