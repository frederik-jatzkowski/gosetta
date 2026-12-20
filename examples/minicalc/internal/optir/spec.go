//go:build gosetta

package optir

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec defines the structured IR on which MiniCalc runs optimizations.
func Spec() *gosetta.IRSpec {
	f := gosetta.NewIRFactory()
	program, stmt, expr := f.Sort("Program"), f.Sort("Stmt"), f.Sort("Expr")
	return f.Spec(program,
		f.Record(program, f.ListField("Statements", stmt), f.SortField("Final", expr)),
		f.Enum(stmt,
			f.Variant("Noop"),
			f.Variant("Let", f.Field[symbolsmodel.Key]("DefKey"), f.SortField("Init", expr)),
		),
		f.Enum(expr,
			f.Variant("Literal", f.Field[int64]("Value")),
			f.Variant("Reference", f.Field[symbolsmodel.Key]("DefKey")),
			f.Variant("Plus", f.SortField("Left", expr), f.SortField("Right", expr)),
			f.Variant("Times", f.SortField("Left", expr), f.SortField("Right", expr)),
		),
	)
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "optir", Package: "optir", Builder: Spec()}
}
