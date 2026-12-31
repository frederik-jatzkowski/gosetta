// Package rules contains helpers that read no index, one index or two.
package rules

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/counts/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model"
)

//golean:export
func Seven(node lengthsmodel.Number) lean.Result[bool, build.Diagnostics] {
	if node.Text == "7" {
		return lean.Err[bool](build.SingleDiagnostic("rules", "rules.seven", "seven"))
	}
	return lean.Ok[bool, build.Diagnostics](true)
}

//golean:export
func Short(node lengthsmodel.Variable, lengths lengthsmodel.AttributeIndex) lean.Result[bool, build.Diagnostics] {
	if lengths.Lookup(node.Key).Get() == 1 {
		return lean.Err[bool](build.SingleDiagnostic("rules", "rules.short", "short"))
	}
	return lean.Ok[bool, build.Diagnostics](true)
}

//golean:export
func Unused(node lengthsmodel.Let, uses countsmodel.Index, lengths lengthsmodel.AttributeIndex) lean.Result[bool, build.Diagnostics] {
	if uses.Lookup(node.Key).Get() == 0 && lengths.Lookup(node.Key).Get() != 1 {
		return lean.Err[bool](build.SingleDiagnostic("rules", "rules.unused", "unused "+node.Name))
	}
	return lean.Ok[bool, build.Diagnostics](true)
}

// Expr replaces a variable with a long name that is read only once.
//
//golean:export
func Expr(expr lengthsmodel.Expr, uses countsmodel.Index, lengths lengthsmodel.AttributeIndex) lean.Option[lengthsmodel.Expr] {
	switch node := expr.Case().(type) {
	case lengthsmodel.Variable:
		if uses.Lookup(node.Key).Get() == 1 && lengths.Lookup(node.Key).Get() > 3 {
			return lean.Some(lengthsmodel.NewExprNumber(lengthsmodel.Number{Text: "1", Span: node.Span}))
		}
	case lengthsmodel.Number:
		return lean.None[lengthsmodel.Expr]()
	case lengthsmodel.Tuple:
		return lean.None[lengthsmodel.Expr]()
	case lengthsmodel.Cell:
		return lean.None[lengthsmodel.Expr]()
	}
	return lean.None[lengthsmodel.Expr]()
}

// Label removes the name of a label.
//
//golean:export
func Label(label lengthsmodel.Label) lean.Option[lengthsmodel.Label] {
	switch node := label.Case().(type) {
	case lengthsmodel.LabelNode:
		if node.Name != "" {
			return lean.Some(lengthsmodel.NewLabelLabelNode(lengthsmodel.LabelNode{Name: "", Span: node.Span}))
		}
	}
	return lean.None[lengthsmodel.Label]()
}
