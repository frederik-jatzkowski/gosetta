//go:build gosetta

package counts

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/counts/count"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/usegraph"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphAnalysisSpec {
	return gosetta.Graphs().AnalysisFactory(usegraph.Spec()).Pass(count.Uses)
}
