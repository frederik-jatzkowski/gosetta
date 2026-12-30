//go:build gosetta

package typedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/numbered/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[types.Type] {
	f := gosetta.Attributes().TreeFactory[types.Type]()
	return f.From(numberedtree.Spec(), "InferredType",
		f.On[numberedmodel.IntLit](),
		f.On[numberedmodel.TrueLit](),
		f.On[numberedmodel.FalseLit](),
		f.On[numberedmodel.AddExpr](),
		f.On[numberedmodel.SubExpr](),
		f.On[numberedmodel.EqExpr](),
		f.On[numberedmodel.LtExpr](),
		f.On[numberedmodel.AndExpr](),
		f.On[numberedmodel.NotExpr](),
	)
}
