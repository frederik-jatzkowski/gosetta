//go:build gosetta

package usegraph

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphIRSpec {
	f := gosetta.Graphs().IRFactory(build.Types())
	binding := f.Vertex("Binding", f.Field[bindingsmodel.Key]("Key"))
	return f.Spec(f.Vertices(binding), f.Edges(f.Edge("Reads", binding, binding)), f.Roots(f.RootSet("Uses", binding)))
}
