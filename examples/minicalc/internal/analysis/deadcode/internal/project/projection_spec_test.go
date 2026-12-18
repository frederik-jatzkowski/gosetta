//go:build gosetta

package project_test

import (
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	defgraphmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph/model"
	projectmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	inferredmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	symbolsmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func TestProjectionSpecChecksCollectors(t *testing.T) {
	const internal = "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/"
	const pass = "analysis/deadcode/internal/"
	graph := defgraph.Stage().Name
	ctx := gosetta.StageContext{
		StageLocation: gosetta.StageLocation{Package: "project", ImportPath: internal + pass + "project", OutputDir: "."},
		Dependencies: map[string]gosetta.StageLocation{
			"inferred": {Package: "inferred", ImportPath: internal + "inferred"},
			graph:      {Package: "defgraph", ImportPath: internal + pass + "defgraph"},
		},
	}
	f := gosetta.NewGraphProjectionPassFactory(inferred.Spec(), defgraph.Spec(), graph)
	for _, test := range []struct {
		spec *gosetta.GraphProjectionSpec
		err  string
	}{
		{f.Pass(f.VerticesFrom("Unknown", projectmodel.Bindings)), "unknown graph family"},
		{f.Pass(f.EdgesFrom("Reads", projectmodel.Bindings)), "collector for Reads returns"},
		{f.Pass(
			f.VerticesFrom[inferredmodel.LetStmt, defgraphmodel.Binding]("Binding", projectmodel.Bindings),
			f.EdgesFrom[inferredmodel.LetStmt, defgraphmodel.ReadsEdge]("Reads", projectmodel.InitializerReads),
			f.RootsFrom[inferredmodel.ProgramNode, symbolsmodel.Key]("ResultUses", projectmodel.FinalUses),
		), ""},
	} {
		_, err := test.spec.Generate(ctx)
		if test.err == "" {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), test.err) {
			t.Fatalf("got %v, want error containing %q", err, test.err)
		}
	}
}
