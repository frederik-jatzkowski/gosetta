package mapping

import (
	"strconv"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/core"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
)

func number(text string) int64 {
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		panic(err)
	}
	return value
}

func MakeValue(text string) core.Expr { return core.MakeValue(number(text)) }

func LowerValue(offset int64, node surface.Literal) lean.Result[core.Expr, build.Diagnostics] {
	value := number(node.Text)
	if value < 0 {
		return lean.Err[core.Expr](build.SingleDiagnostic("lower", "lower.failure", node.Text))
	}
	return lean.Ok[core.Expr, build.Diagnostics](core.MakeValue(value + offset))
}

func EnterUnless(offset int64, _ surface.Unless) lean.Result[int64, build.Diagnostics] {
	return lean.Ok[int64, build.Diagnostics](offset + 100)
}

func EnterGroup(offset int64, _ surface.Group) lean.Result[int64, build.Diagnostics] {
	if offset == 10 {
		return lean.Err[int64](build.SingleDiagnostic("lower", "lower.failure", "group context failed"))
	}
	return lean.Ok[int64, build.Diagnostics](offset + 1000)
}

func EnterBlock(offset int64, _ surface.Block) lean.Result[int64, build.Diagnostics] {
	return lean.Ok[int64, build.Diagnostics](offset + 100)
}

func EnterPair(offset int64, _ surface.Pair) lean.Result[int64, build.Diagnostics] {
	if offset < 0 {
		return lean.Err[int64](build.SingleDiagnostic("lower", "lower.failure", "pair context failed"))
	}
	return lean.Ok[int64, build.Diagnostics](offset + 10)
}

func EmitItem(offset int64, node surface.Item) lean.Result[core.Expr, build.Diagnostics] {
	return LowerValue(offset, surface.Literal{Text: node.Text})
}

func ReturningScalar(_ int64, _ surface.Group) lean.Result[int64, build.Diagnostics] {
	return lean.Ok[int64, build.Diagnostics](1)
}

func ForeignError(_ int64, _ surface.Unless) lean.Result[core.Expr, string] {
	return lean.Ok[core.Expr, string](core.MakeEmpty())
}

func MakeUnless(condition core.Expr, body core.Expr) core.Expr {
	return core.MakeIf(core.MakeNot(condition), body, core.MakeEmpty())
}

func WrongBuildSignature(condition string, body core.Expr) core.Expr {
	return body
}

func LiteralWithDependencies(offset int64, _ symbolsmodel.DefTable, _ declaredmodel.AttributeIndex, text string) lean.Result[int64, build.Diagnostics] {
	return lean.Ok[int64, build.Diagnostics](number(text) + offset)
}

func InitialContext(program surface.Expr) int64 {
	if block, ok := program.Payload.(surface.Block); ok {
		if pair, ok := block.Items.Payload.(surface.Pair); ok {
			if item, ok := pair.Left.Payload.(surface.Item); ok && number(item.Text) < 0 {
				return -101
			}
		}
		return 0
	}
	return 10
}
func InitialCoreContext(core.Expr) int64 { return 0 }
