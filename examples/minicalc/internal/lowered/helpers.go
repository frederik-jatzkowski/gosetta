package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
)

func emitHalt(_ EmptyContext, _ inferred.ProgramNode) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeHalt())
}

func emitAdd(_ EmptyContext, _ inferred.AddExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeAdd())
}

func emitMul(_ EmptyContext, _ inferred.MulExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeMul())
}

func emitPush(_ EmptyContext, node inferred.IntLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakePush(node.Value))
}

func loadSlot(_ EmptyContext, node inferred.VarExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeLoad(node.DefKey.ID))
}

func storeSlot(_ EmptyContext, node inferred.LetStmt) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeStore(node.DefKey.ID))
}
