//go:build gosetta

package specs

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// want "projection helper takes "
func WrongProgram() *gosetta.GraphProjectionSpec {
	return gosetta.Graphs().ProjectionFactory(optir.Spec(), defgraph.Spec()).Pass(wrongProgram)
}

// want "projection helper returns "
func WrongInput() *gosetta.GraphProjectionSpec {
	return gosetta.Graphs().ProjectionFactory(optir.Spec(), defgraph.Spec()).Pass(wrongInput)
}

func ExplicitTypes() *gosetta.GraphProjectionSpec {
	return gosetta.Graphs().ProjectionFactory(optir.Spec(), defgraph.Spec()).
		Pass[optir.Program, defgraphmodel.GraphInput](projectmodel.Project)
}

func wrongProgram(optir.Stmt) defgraphmodel.GraphInput { return defgraphmodel.GraphInput{} }

func wrongInput(optir.Program) defgraphmodel.Graph { return defgraphmodel.EmptyGraph() }
