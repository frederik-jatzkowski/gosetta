//go:build gosetta

// Package functions declares functions by name. Each one also opens a scope for its parameters.
package functions

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(syntax.Spec())
	return f.Pass(f.Namespace("names",
		f.Declarations(
			f.Declare(syntax.FnDecl.UseName, f.VisibleIn[syntax.ProgramNode]()),
			f.Declare(syntax.ParamNode.UseName, f.VisibleIn[syntax.FnDecl]()),
		),
		f.Scopes(
			f.IndependentScope[syntax.ProgramNode](),
			f.ShadowingScope[syntax.FnDecl](),
		),
	))
}
