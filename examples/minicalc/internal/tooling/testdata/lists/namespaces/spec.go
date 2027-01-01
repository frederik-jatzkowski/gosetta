//go:build gosetta

// Package namespaces declares functions and variables independently of each other.
package namespaces

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(syntax.Spec())
	return f.Pass(
		f.Namespace("functions",
			f.Declarations(f.Declare(syntax.FnDecl.UseName, f.VisibleAfter[syntax.FnDecl]())),
			f.Scopes(f.IndependentScope[syntax.ProgramNode]()),
		),
		f.Namespace("variables",
			f.Declarations(
				f.Declare(syntax.ParamNode.UseName, f.VisibleIn[syntax.FnDecl]()),
				f.Declare(syntax.Let.UseName, f.VisibleAfter[syntax.Let]()),
			),
			f.Scopes(f.IndependentScope[syntax.FnDecl](), f.ShadowingScope[syntax.If]()),
		),
		f.Namespace("types",
			f.Declarations(f.Declare(syntax.TypeDecl.UseName, f.VisibleIn[syntax.ProgramNode]())),
			f.Scopes(f.IndependentScope[syntax.ProgramNode]()),
		),
	)
}
