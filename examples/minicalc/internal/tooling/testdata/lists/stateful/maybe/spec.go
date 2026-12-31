//go:build gosetta

package maybe

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/retag"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/tickets"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/predicate"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.OptionalPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().OptionalFactory(build.Types()).Optional(
		resolved.Spec(), predicate.Enabled, tickets.Spec(), retag.Spec(),
	)
}
