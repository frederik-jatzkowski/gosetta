//go:build gosetta

package oneround

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/semantics/types"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/predicate"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/rewrite"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.FixedPointPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().FixedPointFactory(build.Types()).FixedPoint(
		resolved.Spec(), predicate.OneRound, types.Spec(), rewrite.Spec(),
	)
}
