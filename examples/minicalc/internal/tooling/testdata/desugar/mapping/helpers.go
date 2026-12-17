package mapping

import (
	"fmt"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/core"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
)

func LowerValue(offset int64, node surface.Literal) lean.Result[core.Expr, CompileError] {
	if node.Value < 0 {
		return lean.Err[core.Expr](CompileError{Stage: "lower", Message: fmt.Sprint(node.Value)})
	}
	return lean.Ok[core.Expr, CompileError](core.MakeValue(node.Value + offset))
}

func EnterUnless(offset int64, _ surface.Unless) lean.Result[int64, CompileError] {
	return lean.Ok[int64, CompileError](offset + 100)
}

func EnterGroup(offset int64, _ surface.Group) lean.Result[int64, CompileError] {
	if offset == 10 {
		return lean.Err[int64](CompileError{Stage: "lower", Message: "group context failed"})
	}
	return lean.Ok[int64, CompileError](offset + 1000)
}

func EnterBlock(offset int64, _ surface.Block) lean.Result[int64, CompileError] {
	return lean.Ok[int64, CompileError](offset + 100)
}

func EnterPair(offset int64, _ surface.Pair) lean.Result[int64, CompileError] {
	if offset < 0 {
		return lean.Err[int64](CompileError{Stage: "lower", Message: "pair context failed"})
	}
	return lean.Ok[int64, CompileError](offset + 10)
}

func EmitItem(offset int64, node surface.Item) lean.Result[core.Expr, CompileError] {
	return LowerValue(offset, surface.Literal{Value: node.Value})
}

func ReturningScalar(_ int64, _ surface.Group) lean.Result[int64, CompileError] {
	return lean.Ok[int64, CompileError](1)
}

func ForeignError(_ int64, _ surface.Unless) lean.Result[core.Expr, surface.CompileError] {
	return lean.Ok[core.Expr, surface.CompileError](core.MakeEmpty())
}

func MakeUnless(condition core.Expr, body core.Expr) core.Expr {
	return core.MakeIf(core.MakeNot(condition), body, core.MakeEmpty())
}

func WrongBuildSignature(condition string, body core.Expr) core.Expr {
	return body
}

func LiteralWithDependencies(offset int64, _ symbolsmodel.DefTable, _ declaredmodel.AttributeIndex, value int64) lean.Result[int64, CompileError] {
	return lean.Ok[int64, CompileError](value + offset)
}
