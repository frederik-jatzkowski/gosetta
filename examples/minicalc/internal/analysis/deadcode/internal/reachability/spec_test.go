//go:build gosetta

package reachability_test

import (
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/algorithm"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/check"
	reachabilitymodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func TestAnalysisSpecRequiresSelectedGraphAndModeledEntries(t *testing.T) {
	const prefix = "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/"
	graph := "analysis/deadcode/internal/defgraph"
	ctx := specgen.Context{
		StageLocation: specgen.StageLocation{
			Package: "reachability", ImportPath: prefix + "analysis/deadcode/internal/reachability", OutputDir: ".",
		},
		Dependencies: map[string]specgen.StageLocation{
			graph: {Package: "defgraph", ImportPath: prefix + graph},
		},
	}
	f := gosetta.NewGraphAnalysisPassFactory(defgraph.Spec())
	for _, test := range []struct {
		spec *gosetta.GraphAnalysisSpec
		err  string
	}{
		{f.Pass[defgraph.Graph, reachabilitymodel.Entry](algorithm.Compute), ""},
		{f.Pass(check.RootFacts), ""},
		{f.Pass(func(bool) lean.List[reachabilitymodel.Entry] { return lean.List[reachabilitymodel.Entry]{} }), "analysis input"},
		{f.Pass(func(defgraph.Graph) lean.List[uint32] { return lean.List[uint32]{} }), "analysis entry"},
	} {
		_, err := specgen.Render(test.spec, ctx)
		if test.err == "" {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), test.err) {
			t.Fatalf("got %v, want %q", err, test.err)
		}
	}
}
