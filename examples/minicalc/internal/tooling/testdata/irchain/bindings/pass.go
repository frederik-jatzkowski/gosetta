//go:build gosetta

package bindings

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(first.Spec())
	return f.Pass(f.Namespace("names",
		f.Declarations(
			f.Declare(first.Declare.UseName, f.VisibleAfter[first.Declare]()),
		),
		f.Scopes(
			f.IndependentScope[first.Program](),
		),
	))
}
