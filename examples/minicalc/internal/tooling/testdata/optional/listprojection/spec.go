//go:build gosetta

package listprojection

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/listanalysis"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.OptionalPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().OptionalFactory(build.Types()).Optional(
		first.Spec(), build.Settings.ShouldEliminateDeadCode, listanalysis.Spec(), annotated.Spec(),
	)
}
