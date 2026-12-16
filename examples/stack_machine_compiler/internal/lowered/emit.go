package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
)

type Context struct{}

func emitHalt(_ Context, _ typed.ProgramNode) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeHalt())
}

func emitAdd(_ Context, _ typed.AddExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeAdd())
}

func emitSub(_ Context, _ typed.SubExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeSub())
}

func emitEq(_ Context, _ typed.EqExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeEq())
}

func emitLt(_ Context, _ typed.LtExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeLt())
}

func emitAnd(_ Context, _ typed.AndExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeAnd())
}

func emitNot(_ Context, _ typed.NotExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeNot())
}

func emitU8(_ Context, node typed.IntLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](pushU8(node.Value))
}

func emitTrue(_ Context, _ typed.TrueLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakePushBool(true))
}

func emitFalse(_ Context, _ typed.FalseLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakePushBool(false))
}
