//go:build gosetta

package repeat

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/predicate"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/sequence"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.FixedPointPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().FixedPointFactory[build.Settings, build.Diagnostic, build.SourceSpan](build.Types()).FixedPoint(
		resolved.Spec(), predicate.RepeatLimit, sequence.Spec(),
	)
}
