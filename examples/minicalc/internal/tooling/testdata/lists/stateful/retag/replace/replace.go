package replace

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/tickets/model"
)

// Expr appends the ticket to the text of a number.
//
//golean:opaque
func Expr(expr ticketsmodel.Expr) lean.Option[ticketsmodel.Expr] {
	if node, ok := expr.Case().(ticketsmodel.Number); ok {
		node.Text += node.Ticket
		return lean.Some(ticketsmodel.NewExprNumber(node))
	}
	return lean.None[ticketsmodel.Expr]()
}
