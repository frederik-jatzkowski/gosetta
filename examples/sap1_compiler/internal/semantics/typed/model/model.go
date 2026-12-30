package typedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

type Context struct {
	Types lean.OrderedMap[uint32, typedir.Type]
}

//golean:export
func InitialContext(_ hintsmodel.Program) Context {
	return Context{Types: lean.OrderedMap[uint32, typedir.Type]{}}
}

//golean:export
func MakeProgram(_ Context, body typedir.Block) lean.Result[typedir.Program, build.Diagnostics] {
	return lean.Ok[typedir.Program, build.Diagnostics](typedir.MakeProgram(body.Statements))
}

//golean:export
func EmptyBlock(_ Context, _ hintsmodel.EmptyStatements) lean.Result[typedir.Block, build.Diagnostics] {
	return lean.Ok[typedir.Block, build.Diagnostics](typedir.MakeBlock(lean.List[typedir.Stmt]{}))
}

//golean:export
func Prepend(_ Context, head typedir.Stmt, tail typedir.Block) lean.Result[typedir.Block, build.Diagnostics] {
	return lean.Ok[typedir.Block, build.Diagnostics](typedir.MakeBlock(lean.Cons(head, tail.Statements)))
}

// AfterStatement exposes a declaration only to following statements. The
// generated pass checks the head before lowering the tail.
//
//golean:export
func AfterStatement(ctx Context, node hintsmodel.MoreStatements) lean.Result[Context, build.Diagnostics] {
	switch stmt := node.Head.Case().(type) {
	case hintsmodel.LetStmt:
		return lean.Ok[Context, build.Diagnostics](Context{Types: ctx.Types.Insert(stmt.DefKey.ID, bindingType(ctx, stmt.Init))})
	case hintsmodel.AssignStmt:
		return lean.Ok[Context, build.Diagnostics](ctx)
	case hintsmodel.PrintStmt:
		return lean.Ok[Context, build.Diagnostics](ctx)
	case hintsmodel.IfStmt:
		return lean.Ok[Context, build.Diagnostics](ctx)
	case hintsmodel.IfElseStmt:
		return lean.Ok[Context, build.Diagnostics](ctx)
	case hintsmodel.WhileStmt:
		return lean.Ok[Context, build.Diagnostics](ctx)
	case hintsmodel.ReturnStmt:
		return lean.Ok[Context, build.Diagnostics](ctx)
	}
	return lean.Ok[Context, build.Diagnostics](ctx)
}

func bindingType(ctx Context, expr hintsmodel.Expr) typedir.Type {
	switch node := expr.Case().(type) {
	case hintsmodel.Expression:
		if node.Hint.FromBinding {
			return ctx.Types.Find(node.Hint.BindingID).UnwrapOr(typedir.U8)
		}
		return node.Hint.Type
	}
	return typedir.U8
}

func typeOf(expr typedir.Expr) typedir.Type {
	switch node := expr.Case().(type) {
	case typedir.Reference:
		return node.Type
	case typedir.Integer:
		return typedir.U8
	case typedir.Add:
		return typedir.U8
	case typedir.Sub:
		return typedir.U8
	case typedir.Boolean:
		return typedir.Bool
	case typedir.Equal:
		return typedir.Bool
	case typedir.NotEqual:
		return typedir.Bool
	case typedir.Less:
		return typedir.Bool
	case typedir.And:
		return typedir.Bool
	case typedir.Not:
		return typedir.Bool
	}
	return typedir.Bool
}

func diagnostic(code string, message string) build.Diagnostics {
	return diagnosticAt(code, message, lean.None[build.SourceSpan]())
}

func diagnosticAt(code string, message string, span lean.Option[build.SourceSpan]) build.Diagnostics {
	return lean.Cons(build.NewDiagnostic("type", code, message, span), build.Diagnostics{})
}

//golean:export
func CheckInteger(_ Context, node hintsmodel.IntLit) lean.Result[typedir.Expr, build.Diagnostics] {
	if node.Value > 255 {
		return lean.Err[typedir.Expr](diagnosticAt("literal_range", "integer literal must be in 0..255", node.Span))
	}
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeInteger(node.Value))
}

//golean:export
func RejectOversizeInteger(_ Context, node hintsmodel.OversizeIntLit) lean.Result[typedir.Expr, build.Diagnostics] {
	return lean.Err[typedir.Expr](diagnosticAt("literal_range", "integer literal must be in 0..255", node.Span))
}

//golean:export
func MakeTrue(_ Context, _ hintsmodel.TrueLit) lean.Result[typedir.Expr, build.Diagnostics] {
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeBoolean(true))
}

//golean:export
func MakeFalse(_ Context, _ hintsmodel.FalseLit) lean.Result[typedir.Expr, build.Diagnostics] {
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeBoolean(false))
}

//golean:export
func CheckReference(ctx Context, node hintsmodel.VarExpr) lean.Result[typedir.Expr, build.Diagnostics] {
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeReference(node.DefKey, ctx.Types.Find(node.DefKey.ID).UnwrapOr(typedir.U8)))
}

//golean:export
func CheckAnd(_ Context, left typedir.Expr, right typedir.Expr) lean.Result[typedir.Expr, build.Diagnostics] {
	if typeOf(left) != typedir.Bool || typeOf(right) != typedir.Bool {
		return lean.Err[typedir.Expr](diagnostic("operand_type", "And requires Bool operands"))
	}
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeAnd(left, right))
}

//golean:export
func CheckEqual(_ Context, left typedir.Expr, right typedir.Expr) lean.Result[typedir.Expr, build.Diagnostics] {
	if typeOf(left) != typedir.U8 || typeOf(right) != typedir.U8 {
		return lean.Err[typedir.Expr](diagnostic("operand_type", "Equal requires U8 operands"))
	}
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeEqual(left, right))
}

//golean:export
func CheckNotEqual(_ Context, left typedir.Expr, right typedir.Expr) lean.Result[typedir.Expr, build.Diagnostics] {
	if typeOf(left) != typedir.U8 || typeOf(right) != typedir.U8 {
		return lean.Err[typedir.Expr](diagnostic("operand_type", "NotEqual requires U8 operands"))
	}
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeNotEqual(left, right))
}

//golean:export
func CheckLess(_ Context, left typedir.Expr, right typedir.Expr) lean.Result[typedir.Expr, build.Diagnostics] {
	if typeOf(left) != typedir.U8 || typeOf(right) != typedir.U8 {
		return lean.Err[typedir.Expr](diagnostic("operand_type", "Less requires U8 operands"))
	}
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeLess(left, right))
}

//golean:export
func CheckAdd(_ Context, left typedir.Expr, right typedir.Expr) lean.Result[typedir.Expr, build.Diagnostics] {
	if typeOf(left) != typedir.U8 || typeOf(right) != typedir.U8 {
		return lean.Err[typedir.Expr](diagnostic("operand_type", "Add requires U8 operands"))
	}
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeAdd(left, right))
}

//golean:export
func CheckSub(_ Context, left typedir.Expr, right typedir.Expr) lean.Result[typedir.Expr, build.Diagnostics] {
	if typeOf(left) != typedir.U8 || typeOf(right) != typedir.U8 {
		return lean.Err[typedir.Expr](diagnostic("operand_type", "Sub requires U8 operands"))
	}
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeSub(left, right))
}

//golean:export
func CheckNot(_ Context, operand typedir.Expr) lean.Result[typedir.Expr, build.Diagnostics] {
	if typeOf(operand) != typedir.Bool {
		return lean.Err[typedir.Expr](diagnostic("operand_type", "! requires a Bool operand"))
	}
	return lean.Ok[typedir.Expr, build.Diagnostics](typedir.MakeNot(operand))
}

//golean:export
func CheckAssignment(ctx Context, key symbolsmodel.Key, value typedir.Expr) lean.Result[typedir.Stmt, build.Diagnostics] {
	if ctx.Types.Find(key.ID).UnwrapOr(typedir.U8) != typeOf(value) {
		return lean.Err[typedir.Stmt](diagnostic("assignment_type", "assignment value must have the binding's type"))
	}
	return lean.Ok[typedir.Stmt, build.Diagnostics](typedir.MakeAssign(key, value))
}

//golean:export
func CheckPrint(_ Context, value typedir.Expr) lean.Result[typedir.Stmt, build.Diagnostics] {
	if typeOf(value) != typedir.U8 {
		return lean.Err[typedir.Stmt](diagnostic("print_type", "print requires a U8 value"))
	}
	return lean.Ok[typedir.Stmt, build.Diagnostics](typedir.MakePrint(value))
}

//golean:export
func CheckIf(ctx Context, condition typedir.Expr, thenBody typedir.Block) lean.Result[typedir.Stmt, build.Diagnostics] {
	return CheckIfElse(ctx, condition, thenBody, typedir.MakeBlock(lean.List[typedir.Stmt]{}))
}

//golean:export
func CheckIfElse(_ Context, condition typedir.Expr, thenBody, elseBody typedir.Block) lean.Result[typedir.Stmt, build.Diagnostics] {
	if typeOf(condition) != typedir.Bool {
		return lean.Err[typedir.Stmt](diagnostic("condition_type", "if requires a Bool condition"))
	}
	return lean.Ok[typedir.Stmt, build.Diagnostics](typedir.MakeIf(condition, thenBody.Statements, elseBody.Statements))
}

//golean:export
func CheckWhile(_ Context, condition typedir.Expr, body typedir.Block) lean.Result[typedir.Stmt, build.Diagnostics] {
	if typeOf(condition) != typedir.Bool {
		return lean.Err[typedir.Stmt](diagnostic("condition_type", "while requires a Bool condition"))
	}
	return lean.Ok[typedir.Stmt, build.Diagnostics](typedir.MakeWhile(condition, body.Statements))
}
