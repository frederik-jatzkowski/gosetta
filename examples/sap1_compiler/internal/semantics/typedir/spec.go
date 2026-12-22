//go:build gosetta

package typedir

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program, stmt, expr := f.Sort("Program"), f.Sort("Stmt"), f.Sort("Expr")
	block := f.Sort("Block")
	return f.Spec(program,
		f.Record(program, f.ListField("Statements", stmt)),
		// Lower each source block as a single value with a completed list.
		f.Record(block, f.ListField("Statements", stmt)),
		f.Enum(stmt,
			f.Variant("Let", f.Field[symbolsmodel.Key]("DefKey"), f.SortField("Value", expr)),
			f.Variant("Assign", f.Field[symbolsmodel.Key]("DefKey"), f.SortField("Value", expr)),
			f.Variant("Print", f.SortField("Value", expr)),
			f.Variant("If", f.SortField("Condition", expr), f.ListField("Then", stmt), f.ListField("Else", stmt)),
			f.Variant("While", f.SortField("Condition", expr), f.ListField("Body", stmt)),
			f.Variant("Return"),
		),
		f.Enum(expr,
			f.Variant("Integer", f.Field[int64]("Value")),
			f.Variant("Boolean", f.Field[bool]("Value")),
			f.Variant("Reference", f.Field[symbolsmodel.Key]("DefKey"), f.Field[Type]("Type")),
			f.Variant("Add", f.SortField("Left", expr), f.SortField("Right", expr)),
			f.Variant("Sub", f.SortField("Left", expr), f.SortField("Right", expr)),
			f.Variant("Equal", f.SortField("Left", expr), f.SortField("Right", expr)),
			f.Variant("NotEqual", f.SortField("Left", expr), f.SortField("Right", expr)),
			f.Variant("Less", f.SortField("Left", expr), f.SortField("Right", expr)),
			f.Variant("And", f.SortField("Left", expr), f.SortField("Right", expr)),
			f.Variant("Not", f.SortField("Operand", expr)),
		),
	)
}
