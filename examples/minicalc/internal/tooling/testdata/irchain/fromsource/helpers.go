//golean:verify:import examples.minicalc.internal.symbols.Termination
package fromsource

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
)

func emitDeclaration(_ EmptyContext, node syntax.LetStmt) lean.Result[first.Entry, CompileError] {
	return lean.Ok[first.Entry, CompileError](first.MakeDeclare(node.Name))
}

func emitReference(_ EmptyContext, node syntax.VarExpr) lean.Result[first.Entry, CompileError] {
	return lean.Ok[first.Entry, CompileError](first.MakeReference(node.Name))
}
