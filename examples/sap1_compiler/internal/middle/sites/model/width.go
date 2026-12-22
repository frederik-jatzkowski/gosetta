package sitesmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
)

//golean:export
func ExprWidth(value Expr) uint64 {
	switch node := value.Case().(type) {
	case Integer:
		return node.Width
	case Boolean:
		return node.Width
	case Reference:
		return node.Width
	case Add:
		return node.Width
	case Sub:
		return node.Width
	case Equal:
		return node.Width
	case NotEqual:
		return node.Width
	case Less:
		return node.Width
	case And:
		return node.Width
	case Not:
		return node.Width
	}
	return 0
}

//golean:export
func StmtWidth(value Stmt) uint64 {
	switch node := value.Case().(type) {
	case Let:
		return node.Width
	case Assign:
		return node.Width
	case Print:
		return node.Width
	case If:
		return node.Width
	case While:
		return node.Width
	case Return:
		return node.Width
	}
	return 0
}

//golean:export
func StatementsWidth(values lean.List[Stmt]) uint64 { return lean.FoldList(values, 0, addWidth) }

func addWidth(value Stmt, sum uint64) uint64 { return sum + StmtWidth(value) }

//golean:export
func WidthProgram(n Program) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + StatementsWidth(n.Statements))
}

//golean:export
func WidthLet(n Let) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Value))
}

//golean:export
func WidthAssign(n Assign) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Value))
}

//golean:export
func WidthPrint(n Print) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Value))
}

//golean:export
func WidthIf(n If) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Condition) + StatementsWidth(n.Then) + StatementsWidth(n.Else))
}

//golean:export
func WidthWhile(n While) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Condition) + StatementsWidth(n.Body))
}

//golean:export
func WidthNot(n Not) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Operand))
}

//golean:export
func WidthAdd(n Add) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Left) + ExprWidth(n.Right))
}

//golean:export
func WidthSub(n Sub) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Left) + ExprWidth(n.Right))
}

//golean:export
func WidthEqual(n Equal) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Left) + ExprWidth(n.Right))
}

//golean:export
func WidthNotEqual(n NotEqual) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Left) + ExprWidth(n.Right))
}

//golean:export
func WidthLess(n Less) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Left) + ExprWidth(n.Right))
}

//golean:export
func WidthAnd(n And) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](1 + ExprWidth(n.Left) + ExprWidth(n.Right))
}
