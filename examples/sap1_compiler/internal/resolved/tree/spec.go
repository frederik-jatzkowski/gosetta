//go:build gosetta

package resolvedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[symbolsmodel.Key] {
	f := gosetta.Attributes().TreeFactory[symbolsmodel.Key]()
	return f.From(syntax.Spec(), "DefKey", f.On[syntax.LetStmt](), f.On[syntax.AssignStmt](), f.On[syntax.VarExpr]())
}
