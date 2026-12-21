//go:build gosetta

package syntax

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec declares MiniCalc's grammar and flat AST variants.
func Spec() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	program := f.NonTerminal("Program")
	statements := f.NonTerminal("Statements")
	stmt := f.NonTerminal("Stmt")
	hoisted := f.NonTerminal("Hoisted")
	expr := f.NonTerminal("Expr")
	return f.Spec(program, f.Productions(
		f.Production(program, "ProgramNode",
			f.Child(statements, "Statements"),
			f.Child(expr, "Final"),
		),
		f.Production(statements, "EmptyStatements"),
		f.Production(statements, "MoreStatements",
			f.Child(stmt, "Head"),
			f.Child(statements, "Tail"),
		),
		f.Production(statements, "SequenceStatements",
			f.Term[tokens.SequenceToken](),
			f.Child(statements, "First"),
			f.Term[tokens.BarToken](),
			f.Child(statements, "Second"),
		),
		f.Production(statements, "Block",
			f.Term[tokens.OpenToken](),
			f.Child(hoisted, "Header"),
			f.Child(statements, "Body"),
			f.Term[tokens.CloseToken](),
		),
		f.Production(statements, "IsolatedBlock",
			f.Term[tokens.IsolateOpenToken](),
			f.Child(statements, "Body"),
			f.Term[tokens.IsolateCloseToken](),
		),
		f.Production(stmt, "LetStmt",
			f.Term[tokens.LetToken](),
			f.Payload[tokens.IdentToken]("Name"),
			f.Term[tokens.ColonToken](),
			f.Payload[tokens.TypeIntToken]("TypeName"),
			f.Term[tokens.AssignToken](),
			f.Child(expr, "Init"),
			f.Term[tokens.SemicolonToken](),
		),
		f.Production(hoisted, "HoistedStmt",
			f.Term[tokens.TypeIntToken](),
			f.Payload[tokens.IdentToken]("Name"),
			f.Term[tokens.SemicolonToken](),
		),
		f.Production(expr, "IntLit",
			f.Payload[tokens.IntToken]("Value"),
		),
		f.Production(expr, "VarExpr",
			f.Payload[tokens.IdentToken]("Name"),
		),
		f.Production(expr, "AddExpr",
			f.Child(expr, "Left"),
			f.Term[tokens.PlusToken](),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "MulExpr",
			f.Child(expr, "Left"),
			f.Term[tokens.StarToken](),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "GroupExpr",
			f.Term[tokens.LParenToken](),
			f.Child(expr, "Inner"),
			f.Term[tokens.RParenToken](),
		),
	), f.Precedence(
		f.Left(f.Term[tokens.PlusToken]()),
		f.Left(f.Term[tokens.StarToken]()),
	),
	)
}
