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
		Production(program).
		Child(statements, "Statements").
		Child(expr, "Final").
		As("ProgramNode").EndProduction().
		Production(statements).
		As("EmptyStatements").EndProduction().
		Production(statements).
		Child(stmt, "Head").
		Child(statements, "Tail").
		As("MoreStatements").EndProduction().
		Production(statements).Term[tokens.SequenceToken]().Child(statements, "First").Term[tokens.BarToken]().Child(statements, "Second").As("SequenceStatements").EndProduction().
		Production(statements).Term[tokens.OpenToken]().Child(hoisted, "Header").Child(statements, "Body").Term[tokens.CloseToken]().As("Block").EndProduction().
		Production(statements).Term[tokens.IsolateOpenToken]().Child(statements, "Body").Term[tokens.IsolateCloseToken]().As("IsolatedBlock").EndProduction().
		Production(stmt).
		Term[tokens.LetToken]().
		Payload[tokens.IdentToken]("Name").
		Term[tokens.ColonToken]().
		Payload[tokens.TypeIntToken]("TypeName").
		Term[tokens.AssignToken]().
		Child(expr, "Init").
		Term[tokens.SemicolonToken]().
		As("LetStmt").EndProduction().
		Production(hoisted).Term[tokens.TypeIntToken]().Payload[tokens.IdentToken]("Name").Term[tokens.SemicolonToken]().As("HoistedStmt").EndProduction().
		Production(expr).
		Payload[tokens.IntToken]("Value").
		As("IntLit").EndProduction().
		Production(expr).
		Payload[tokens.IdentToken]("Name").
		As("VarExpr").EndProduction().
		Production(expr).
		Child(expr, "Left").
		Term[tokens.PlusToken]().
		Child(expr, "Right").
		As("AddExpr").EndProduction().
		Production(expr).
		Child(expr, "Left").
		Term[tokens.StarToken]().
		Child(expr, "Right").
		As("MulExpr").EndProduction().
		Production(expr).
		Term[tokens.LParenToken]().
		Child(expr, "Inner").
		Term[tokens.RParenToken]().
		As("GroupExpr").EndProduction().
		Left[tokens.PlusToken]().
		Left[tokens.StarToken]()
}
