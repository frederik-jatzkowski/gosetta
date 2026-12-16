package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
)

type Context struct{}

func emitHalt(_ Context, _ inferred.ProgramNode) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeHalt())
}

func emitAdd(_ Context, _ inferred.AddExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeAdd())
}

func emitMul(_ Context, _ inferred.MulExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeMul())
}

func emitPush(_ Context, node inferred.IntLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakePush(node.Value))
}

func loadSlot(_ Context, node inferred.VarExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeLoad(node.DefKey.ID))
}

func storeSlot(_ Context, node inferred.LetStmt) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeStore(node.DefKey.ID))
}
