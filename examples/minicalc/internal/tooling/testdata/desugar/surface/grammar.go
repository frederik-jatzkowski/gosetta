//go:build gosetta

package surface

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Grammar describes the handwritten nodes of this package, as if generated.
func Grammar() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	expr := f.NonTerminal("Expr")
	return f.Spec(expr, f.Productions(
		f.Production(expr, "Literal", f.Payload[tokens.IntToken]("Text")),
		f.Production(expr, "Group", f.Term[tokens.LParenToken](), f.Child(expr, "Inner"), f.Term[tokens.RParenToken]()),
		f.Production(expr, "Unless", f.Term[tokens.LetToken](), f.Child(expr, "Condition"), f.Term[tokens.AssignToken](), f.Child(expr, "Body"), f.Term[tokens.SemicolonToken]()),
	))
}

// BlockGrammar adds a second sort to Grammar.
func BlockGrammar() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	expr, items := f.NonTerminal("Expr"), f.NonTerminal("Items")
	return f.Spec(expr, f.Productions(
		f.Production(expr, "Literal", f.Payload[tokens.IntToken]("Text")),
		f.Production(expr, "Group", f.Term[tokens.LParenToken](), f.Child(expr, "Inner"), f.Term[tokens.RParenToken]()),
		f.Production(expr, "Unless", f.Term[tokens.LetToken](), f.Child(expr, "Condition"), f.Term[tokens.AssignToken](), f.Child(expr, "Body"), f.Term[tokens.SemicolonToken]()),
		f.Production(expr, "Block", f.Term[tokens.SemicolonToken](), f.Child(items, "Items"), f.Term[tokens.RParenToken]()),
		f.Production(items, "Item", f.Payload[tokens.IntToken]("Text")),
		f.Production(items, "Pair", f.Child(items, "Left"), f.Term[tokens.AssignToken](), f.Child(items, "Right")),
	), f.Precedence(f.Right(f.Term[tokens.AssignToken]())))
}

// UnusedSortGrammar has a sort that no other sort refers to.
func UnusedSortGrammar() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	expr, unused := f.NonTerminal("Expr"), f.NonTerminal("Unused")
	return f.Spec(expr, f.Productions(
		f.Production(expr, "Literal", f.Payload[tokens.IntToken]("Text")),
		f.Production(expr, "Group", f.Child(expr, "Inner")),
		f.Production(expr, "Unless", f.Child(expr, "Condition"), f.Child(expr, "Body")),
		f.Production(unused, "UnusedNode"),
	))
}
