//go:build gosetta

package uses

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/usegraph"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphProjectionSpec {
	return gosetta.Graphs().ProjectionFactory(resolved.Spec(), usegraph.Spec()).Pass(project)
}
