package hintsmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints/hint"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

func fixed(t typedir.Type) lean.Result[hint.Hint, build.Diagnostics] {
	return lean.Ok[hint.Hint, build.Diagnostics](hint.Hint{Type: t, FromBinding: false, BindingID: 0})
}

//golean:export
func OfIntLit(_ IntLit) lean.Result[hint.Hint, build.Diagnostics] { return fixed(typedir.U8) }

//golean:export
func OfOversizeIntLit(_ OversizeIntLit) lean.Result[hint.Hint, build.Diagnostics] {
	return fixed(typedir.U8)
}

//golean:export
func OfAdd(_ Add) lean.Result[hint.Hint, build.Diagnostics] { return fixed(typedir.U8) }

//golean:export
func OfSub(_ Sub) lean.Result[hint.Hint, build.Diagnostics] { return fixed(typedir.U8) }

//golean:export
func OfTrueLit(_ TrueLit) lean.Result[hint.Hint, build.Diagnostics] { return fixed(typedir.Bool) }

//golean:export
func OfFalseLit(_ FalseLit) lean.Result[hint.Hint, build.Diagnostics] { return fixed(typedir.Bool) }

//golean:export
func OfEqual(_ Equal) lean.Result[hint.Hint, build.Diagnostics] { return fixed(typedir.Bool) }

//golean:export
func OfNotEqual(_ NotEqual) lean.Result[hint.Hint, build.Diagnostics] { return fixed(typedir.Bool) }

//golean:export
func OfLess(_ Less) lean.Result[hint.Hint, build.Diagnostics] { return fixed(typedir.Bool) }

//golean:export
func OfAndBinary(_ AndBinary) lean.Result[hint.Hint, build.Diagnostics] { return fixed(typedir.Bool) }

//golean:export
func OfNegate(_ Negate) lean.Result[hint.Hint, build.Diagnostics] { return fixed(typedir.Bool) }

//golean:export
func OfVarExpr(node VarExpr) lean.Result[hint.Hint, build.Diagnostics] {
	return lean.Ok[hint.Hint, build.Diagnostics](hint.Hint{Type: typedir.U8, FromBinding: true, BindingID: node.DefKey.ID})
}

//golean:export
func OfExpression(node Expression) lean.Result[hint.Hint, build.Diagnostics] {
	switch inner := node.Inner.Case().(type) {
	case AndBase:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case AndBinary:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	}
	return fixed(typedir.U8)
}

//golean:export
func OfAndBase(node AndBase) lean.Result[hint.Hint, build.Diagnostics] {
	switch inner := node.Inner.Case().(type) {
	case CmpBase:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case Equal:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case NotEqual:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case Less:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	}
	return fixed(typedir.U8)
}

//golean:export
func OfCmpBase(node CmpBase) lean.Result[hint.Hint, build.Diagnostics] {
	switch inner := node.Inner.Case().(type) {
	case AddBase:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case Add:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case Sub:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	}
	return fixed(typedir.U8)
}

//golean:export
func OfAddBase(node AddBase) lean.Result[hint.Hint, build.Diagnostics] {
	switch inner := node.Inner.Case().(type) {
	case UnaryBase:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case Negate:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	}
	return fixed(typedir.U8)
}

//golean:export
func OfUnaryBase(node UnaryBase) lean.Result[hint.Hint, build.Diagnostics] {
	switch inner := node.Inner.Case().(type) {
	case IntLit:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case OversizeIntLit:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case TrueLit:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case FalseLit:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case VarExpr:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	case Group:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	}
	return fixed(typedir.U8)
}

//golean:export
func OfGroup(node Group) lean.Result[hint.Hint, build.Diagnostics] {
	switch inner := node.Inner.Case().(type) {
	case Expression:
		return lean.Ok[hint.Hint, build.Diagnostics](inner.Hint)
	}
	return fixed(typedir.U8)
}
