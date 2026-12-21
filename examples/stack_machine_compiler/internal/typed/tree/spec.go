//go:build gosetta

package typedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[types.Type] {
	f := gosetta.Attributes().TreeFactory[types.Type]()
	return f.From(syntax.Spec(), "InferredType",
		f.On[syntax.IntLit](),
		f.On[syntax.TrueLit](),
		f.On[syntax.FalseLit](),
		f.On[syntax.AddExpr](),
		f.On[syntax.SubExpr](),
		f.On[syntax.EqExpr](),
		f.On[syntax.LtExpr](),
		f.On[syntax.AndExpr](),
		f.On[syntax.NotExpr](),
	)
}
