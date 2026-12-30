//go:build gosetta

package loop

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/lengths"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/shrink"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/predicate"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.FixedPointPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().FixedPointFactory(build.Types()).FixedPoint(
		resolved.Spec(), predicate.RepeatLimit, lengths.Spec(), shrink.Spec(),
	)
}
