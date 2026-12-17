package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/model"
)

type Context struct{}

//golean:export
func EmitHalt(_ Context, _ typedmodel.ProgramNode) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeHalt())
}

//golean:export
func EmitAdd(_ Context, _ typedmodel.AddExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeAdd())
}

//golean:export
func EmitSub(_ Context, _ typedmodel.SubExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeSub())
}

//golean:export
func EmitEq(_ Context, _ typedmodel.EqExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeEq())
}

//golean:export
func EmitLt(_ Context, _ typedmodel.LtExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeLt())
}

//golean:export
func EmitAnd(_ Context, _ typedmodel.AndExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeAnd())
}

//golean:export
func EmitNot(_ Context, _ typedmodel.NotExpr) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakeNot())
}

//golean:export
func EmitU8(_ Context, node typedmodel.IntLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](pushU8(node.Value))
}

//golean:export
func EmitTrue(_ Context, _ typedmodel.TrueLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakePushBool(true))
}

//golean:export
func EmitFalse(_ Context, _ typedmodel.FalseLit) lean.Result[ir.Op, CompileError] {
	return lean.Ok[ir.Op, CompileError](ir.MakePushBool(false))
}
