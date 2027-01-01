//go:build gosetta

package bindings

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(syntax.Spec())
	return f.Pass(f.Namespace("variables",
		f.Declarations(
			f.Declare(syntax.ParamNode.UseName, f.VisibleIn[syntax.FnDecl]()),
			f.Declare(syntax.Let.UseName, f.VisibleAfter[syntax.Let]()),
		),
		f.Scopes(
			f.IndependentScope[syntax.FnDecl](),
			f.ShadowingScope[syntax.If](),
			f.ShadowingScope[syntax.AlternativeNode](),
		),
	))
}
