//go:build gosetta

package specs

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// want "unknown graph family"
func UnknownFamily() *gosetta.GraphProjectionSpec {
	f := gosetta.Graphs().ProjectionFactory(optir.Spec(), defgraph.Spec())
	return f.Pass(f.VerticesFrom("Unknown", projectmodel.Bindings))
}

// want "collector for Reads returns"
func WrongCollector() *gosetta.GraphProjectionSpec {
	f := gosetta.Graphs().ProjectionFactory(optir.Spec(), defgraph.Spec())
	return f.Pass(f.EdgesFrom("Reads", projectmodel.Bindings))
}

func ExplicitTypes() *gosetta.GraphProjectionSpec {
	f := gosetta.Graphs().ProjectionFactory(optir.Spec(), defgraph.Spec())
	return f.Pass(
		f.VerticesFrom[optir.Let, defgraphmodel.Binding]("Binding", projectmodel.Bindings),
		f.EdgesFrom[optir.Let, defgraphmodel.ReadsEdge]("Reads", projectmodel.InitializerReads),
		f.RootsFrom[optir.Program, symbolsmodel.Key]("ResultUses", projectmodel.FinalUses),
	)
}
