package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
)

type Context struct{}

//golean:export
func EmitHalt(_ Context, _ optir.Program) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeHalt())
}

//golean:export
func EmitAdd(_ Context, _ optir.Plus) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeAdd())
}

//golean:export
func EmitMul(_ Context, _ optir.Times) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeMul())
}

//golean:export
func EmitPush(_ Context, node optir.Literal) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakePush(node.Value))
}

//golean:export
func LoadSlot(_ Context, node optir.Reference) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeLoad(node.DefKey.ID))
}

//golean:export
func StoreSlot(_ Context, node optir.Let) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeStore(node.DefKey.ID))
}
