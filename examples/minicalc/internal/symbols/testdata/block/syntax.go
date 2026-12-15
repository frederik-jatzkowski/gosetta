//go:build gosetta

package syntax

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

var (
	program    = gosetta.NonTerminal("Program")
	statements = gosetta.NonTerminal("Statements")
	stmt       = gosetta.NonTerminal("Stmt")
	hoisted    = gosetta.NonTerminal("Hoisted")
	expr       = gosetta.NonTerminal("Expr")
)

// Spec declares MiniCalc's grammar and flat AST variants.
func Spec() *gosetta.SyntaxSpec {
	return gosetta.NewSyntaxSpec().
		Start(program).
		Grammar(
			gosetta.From(program).Produce().
				Child(statements, "Statements").
				Child(expr, "Final").
				As("ProgramNode"),

			gosetta.From(statements).Produce().
				As("EmptyStatements"),

			gosetta.From(statements).Produce().
				Child(stmt, "Head").
				Child(statements, "Tail").
				As("MoreStatements"),
			gosetta.From(statements).Produce().Term[tokens.SequenceToken]().Child(statements, "First").Term[tokens.BarToken]().Child(statements, "Second").As("SequenceStatements"),
			gosetta.From(statements).Produce().Term[tokens.OpenToken]().Child(hoisted, "Header").Child(statements, "Body").Term[tokens.CloseToken]().As("Block"),
			gosetta.From(statements).Produce().Term[tokens.IsolateOpenToken]().Child(statements, "Body").Term[tokens.IsolateCloseToken]().As("IsolatedBlock"),

			gosetta.From(stmt).Produce().
				Term[tokens.LetToken]().
				Payload[tokens.IdentToken]("Name").
				Term[tokens.ColonToken]().
				Payload[tokens.TypeIntToken]("TypeName").
				Term[tokens.AssignToken]().
				Child(expr, "Init").
				Term[tokens.SemicolonToken]().
				As("LetStmt"),
			gosetta.From(hoisted).Produce().Term[tokens.TypeIntToken]().Payload[tokens.IdentToken]("Name").Term[tokens.SemicolonToken]().As("HoistedStmt"),

			gosetta.From(expr).Produce().
				Payload[tokens.IntToken]("Value").
				As("IntLit"),

			gosetta.From(expr).Produce().
				Payload[tokens.IdentToken]("Name").
				As("VarExpr"),

			gosetta.From(expr).Produce().
				Child(expr, "Left").
				Term[tokens.PlusToken]().
				Child(expr, "Right").
				As("AddExpr"),

			gosetta.From(expr).Produce().
				Child(expr, "Left").
				Term[tokens.StarToken]().
				Child(expr, "Right").
				As("MulExpr"),

			gosetta.From(expr).Produce().
				Term[tokens.LParenToken]().
				Child(expr, "Inner").
				Term[tokens.RParenToken]().
				As("GroupExpr"),
		).
		Left[tokens.PlusToken]().
		Left[tokens.StarToken]()
}
