package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
)

type Context struct{}

//golean:export
func EmitHalt(_ Context, _ inferredmodel.ProgramNode) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeHalt())
}

//golean:export
func EmitAdd(_ Context, _ inferredmodel.AddExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeAdd())
}

//golean:export
func EmitMul(_ Context, _ inferredmodel.MulExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeMul())
}

//golean:export
func EmitPush(_ Context, node inferredmodel.IntLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakePush(node.Value))
}

//golean:export
func LoadSlot(_ Context, node inferredmodel.VarExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeLoad(node.DefKey.ID))
}

//golean:export
func StoreSlot(_ Context, node inferredmodel.LetStmt) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeStore(node.DefKey.ID))
}
