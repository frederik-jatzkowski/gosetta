package fromsourcemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
)

type Context struct{}

//golean:export
func EmitDeclaration(_ Context, node syntax.LetStmt) lean.Result[first.Entry, build.Diagnostics] {
	return lean.Ok[first.Entry, build.Diagnostics](first.MakeDeclare(node.Name))
}

//golean:export
func EmitReference(_ Context, node syntax.VarExpr) lean.Result[first.Entry, build.Diagnostics] {
	return lean.Ok[first.Entry, build.Diagnostics](first.MakeReference(node.Name, node.Span))
}

//golean:export
func InitialContext(_ syntax.Program) Context { return Context{} }
