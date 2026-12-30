package rewritemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
)

//golean:export
func Constant(value ir.Value) lean.Option[ir.Value] {
	switch node := value.Case().(type) {
	case ir.Constant:
		if node.Value == 1 {
			return lean.Some(ir.MakeConstant(2))
		}
	case ir.Load:
	case ir.Group:
	case ir.Pair:
	}
	return lean.None[ir.Value]()
}

//golean:export
func Scalar(typ ir.Type) lean.Option[ir.Type] {
	switch node := typ.Case().(type) {
	case ir.Scalar:
		if node.Size == 8 {
			return lean.Some(ir.MakeScalar(4))
		}
	case ir.Composite:
	}
	return lean.None[ir.Type]()
}
