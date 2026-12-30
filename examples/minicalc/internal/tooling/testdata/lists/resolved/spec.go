//go:build gosetta

package resolved

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	table := bindings.Spec()
	f := gosetta.Attributes().PassFactory(resolvedtree.Spec(), syntax.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[syntax.Let]().FromDeclaration(table),
		f.For[syntax.Variable]().FromReference(table, syntax.Variable.UseName),
	))
}
