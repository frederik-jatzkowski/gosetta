package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
)

func emitHalt(_ EmptyContext, _ typed.ProgramNode) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeHalt())
}

func emitAdd(_ EmptyContext, _ typed.AddExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeAdd())
}

func emitSub(_ EmptyContext, _ typed.SubExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeSub())
}

func emitEq(_ EmptyContext, _ typed.EqExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeEq())
}

func emitLt(_ EmptyContext, _ typed.LtExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeLt())
}

func emitAnd(_ EmptyContext, _ typed.AndExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeAnd())
}

func emitNot(_ EmptyContext, _ typed.NotExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeNot())
}

func emitU8(_ EmptyContext, node typed.IntLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](pushU8(node.Value))
}

func emitTrue(_ EmptyContext, _ typed.TrueLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakePushBool(true))
}

func emitFalse(_ EmptyContext, _ typed.FalseLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakePushBool(false))
}
