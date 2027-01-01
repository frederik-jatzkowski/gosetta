//go:build gosetta

// Package named resolves the names of several namespaces. A label refers to a function.
package named

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/namespaces"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/namespaces/named/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	table := namespaces.Spec()
	f := gosetta.Attributes().PassFactory(namedtree.Spec(), syntax.Spec())
	return f.Pass(f.Rules(
		f.For[syntax.FnDecl]().FromDeclaration(table),
		f.For[syntax.ParamNode]().FromDeclaration(table),
		f.For[syntax.Let]().FromDeclaration(table),
		f.For[syntax.LabelNode]().FromReference(table, "functions", syntax.LabelNode.UseName),
		f.For[syntax.Variable]().FromReference(table, "variables", syntax.Variable.UseName),
	))
}
