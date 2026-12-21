//go:build gosetta

package inferredtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[types.Type] {
	f := gosetta.Attributes().TreeFactory[types.Type]()
	return f.From(declaredtree.Spec(), "InferredType",
		f.On[declaredmodel.IntLit](),
		f.On[declaredmodel.VarExpr](),
		f.On[declaredmodel.GroupExpr](),
		f.On[declaredmodel.AddExpr](),
		f.On[declaredmodel.MulExpr](),
	)
}
