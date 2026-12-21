//go:build gosetta

package resolvedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[symbolsmodel.Key] {
	f := gosetta.Attributes().TreeFactory[symbolsmodel.Key]()
	return f.From(syntax.Spec(), "DefKey",
		f.On[syntax.LetStmt](),
		f.On[syntax.VarExpr](),
	)
}
