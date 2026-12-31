package replace

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model"
)

// Expr replaces variables that have a long name by its length and drops the
// last digit of a number.
//
//golean:opaque
func Expr(expr lengthsmodel.Expr, index lengthsmodel.AttributeIndex) lean.Option[lengthsmodel.Expr] {
	text := ""
	switch node := expr.Case().(type) {
	case lengthsmodel.Variable:
		if length := index.Lookup(node.Key).UnwrapOr(0); length > 3 {
			text = strconv.FormatUint(length, 10)
		}
	case lengthsmodel.Number:
		text = node.Text[:len(node.Text)-1]
	}
	if text == "" {
		return lean.None[lengthsmodel.Expr]()
	}
	return lean.Some(lengthsmodel.NewExprNumber(lengthsmodel.Number{Text: text}))
}
