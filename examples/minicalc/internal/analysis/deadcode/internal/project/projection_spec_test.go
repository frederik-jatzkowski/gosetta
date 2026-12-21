//go:build gosetta

package project_test

import (
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	defgraphmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph/model"
	projectmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	symbolsmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func TestProjectionSpecChecksCollectors(t *testing.T) {
	const internal = "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/"
	const pass = "analysis/deadcode/internal/"
	graph := "analysis/deadcode/internal/defgraph"
	ctx := specgen.Context{
		StageLocation: specgen.StageLocation{Package: "project", ImportPath: internal + pass + "project", OutputDir: "."},
		Dependencies: map[string]specgen.StageLocation{
			"optir": {Package: "optir", ImportPath: internal + "optir"},
			graph:   {Package: "defgraph", ImportPath: internal + pass + "defgraph"},
		},
	}
	f := gosetta.NewGraphProjectionPassFactory(optir.Spec(), defgraph.Spec())
	for _, test := range []struct {
		spec *gosetta.GraphProjectionSpec
		err  string
	}{
		{f.Pass(f.VerticesFrom("Unknown", projectmodel.Bindings)), "unknown graph family"},
		{f.Pass(f.EdgesFrom("Reads", projectmodel.Bindings)), "collector for Reads returns"},
		{f.Pass(
			f.VerticesFrom[optir.Let, defgraphmodel.Binding]("Binding", projectmodel.Bindings),
			f.EdgesFrom[optir.Let, defgraphmodel.ReadsEdge]("Reads", projectmodel.InitializerReads),
			f.RootsFrom[optir.Program, symbolsmodel.Key]("ResultUses", projectmodel.FinalUses),
		), ""},
	} {
		_, err := specgen.Render(test.spec, ctx)
		if test.err == "" {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), test.err) {
			t.Fatalf("got %v, want error containing %q", err, test.err)
		}
	}
}
