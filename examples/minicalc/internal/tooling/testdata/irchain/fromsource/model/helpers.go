package fromsourcemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
)

type Context struct{}

//golean:export
func EmitDeclaration(_ Context, node syntax.LetStmt) lean.Result[first.Entry, CompileError] {
	return lean.Ok[first.Entry, CompileError](first.MakeDeclare(node.Name))
}

//golean:export
func EmitReference(_ Context, node syntax.VarExpr) lean.Result[first.Entry, CompileError] {
	return lean.Ok[first.Entry, CompileError](first.MakeReference(node.Name))
}
