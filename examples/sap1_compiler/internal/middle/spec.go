//go:build gosetta

package middle

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/construct"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/comparebranches"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/staticoperands"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssacheck"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(
		sites.Spec(), construct.Spec(), optimize.Spec(), comparebranches.Spec(), staticoperands.Spec(), ssacheck.Spec(),
	)
}
