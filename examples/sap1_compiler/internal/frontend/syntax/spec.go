//go:build gosetta

package syntax

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/frontend/tokens"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	program := f.NonTerminal("Program")
	block := f.NonTerminal("Block")
	stmts := f.NonTerminal("Stmts")
	stmt := f.NonTerminal("Stmt")
	expr := f.NonTerminal("Expr")
	andExpr := f.NonTerminal("AndExpr")
	cmpExpr := f.NonTerminal("CmpExpr")
	addExpr := f.NonTerminal("AddExpr")
	unaryExpr := f.NonTerminal("UnaryExpr")
	primary := f.NonTerminal("Primary")
	return f.Spec(program, f.Productions(
		f.Production(program, "ProgramNode", f.Term[tokens.FuncToken](), f.Term[tokens.MainToken](), f.Term[tokens.LParenToken](), f.Term[tokens.RParenToken](), f.Child(block, "Body")),
		f.Production(block, "BlockNode", f.Term[tokens.LBraceToken](), f.Child(stmts, "Statements"), f.Term[tokens.RBraceToken]()),
		f.Production(stmts, "EmptyStatements"),
		f.Production(stmts, "MoreStatements", f.Child(stmt, "Head"), f.Child(stmts, "Tail")),
		f.Production(stmt, "LetStmt", f.Term[tokens.LetToken](), f.Payload[tokens.IdentToken]("Name"), f.Term[tokens.AssignToken](), f.Child(expr, "Init"), f.Term[tokens.SemiToken]()),
		f.Production(stmt, "AssignStmt", f.Payload[tokens.IdentToken]("Name"), f.Term[tokens.AssignToken](), f.Child(expr, "Value"), f.Term[tokens.SemiToken]()),
		f.Production(stmt, "PrintStmt", f.Term[tokens.PrintToken](), f.Term[tokens.LParenToken](), f.Child(expr, "Value"), f.Term[tokens.RParenToken](), f.Term[tokens.SemiToken]()),
		f.Production(stmt, "IfStmt", f.Term[tokens.IfToken](), f.Term[tokens.LParenToken](), f.Child(expr, "Condition"), f.Term[tokens.RParenToken](), f.Child(block, "Then")),
		f.Production(stmt, "IfElseStmt", f.Term[tokens.IfToken](), f.Term[tokens.LParenToken](), f.Child(expr, "Condition"), f.Term[tokens.RParenToken](), f.Child(block, "Then"), f.Term[tokens.ElseToken](), f.Child(block, "Else")),
		f.Production(stmt, "WhileStmt", f.Term[tokens.WhileToken](), f.Term[tokens.LParenToken](), f.Child(expr, "Condition"), f.Term[tokens.RParenToken](), f.Child(block, "Body")),
		f.Production(stmt, "ReturnStmt", f.Term[tokens.ReturnToken](), f.Term[tokens.SemiToken]()),
		f.Production(expr, "Expression", f.Child(andExpr, "Inner")),
		f.Production(andExpr, "AndBase", f.Child(cmpExpr, "Inner")),
		f.Production(andExpr, "AndBinary", f.Child(andExpr, "Left"), f.Term[tokens.AndToken](), f.Child(cmpExpr, "Right")),
		f.Production(cmpExpr, "CmpBase", f.Child(addExpr, "Inner")),
		f.Production(cmpExpr, "Equal", f.Child(addExpr, "Left"), f.Term[tokens.EqToken](), f.Child(addExpr, "Right")),
		f.Production(cmpExpr, "NotEqual", f.Child(addExpr, "Left"), f.Term[tokens.NeToken](), f.Child(addExpr, "Right")),
		f.Production(cmpExpr, "Less", f.Child(addExpr, "Left"), f.Term[tokens.LtToken](), f.Child(addExpr, "Right")),
		f.Production(addExpr, "AddBase", f.Child(unaryExpr, "Inner")),
		f.Production(addExpr, "Add", f.Child(addExpr, "Left"), f.Term[tokens.PlusToken](), f.Child(unaryExpr, "Right")),
		f.Production(addExpr, "Sub", f.Child(addExpr, "Left"), f.Term[tokens.MinusToken](), f.Child(unaryExpr, "Right")),
		f.Production(unaryExpr, "UnaryBase", f.Child(primary, "Inner")),
		f.Production(unaryExpr, "Negate", f.Term[tokens.NotToken](), f.Child(unaryExpr, "Operand")),
		f.Production(primary, "IntLit", f.Payload[tokens.IntToken]("Value")),
		f.Production(primary, "OversizeIntLit", f.Term[tokens.OversizeIntToken]()),
		f.Production(primary, "TrueLit", f.Term[tokens.TrueToken]()),
		f.Production(primary, "FalseLit", f.Term[tokens.FalseToken]()),
		f.Production(primary, "VarExpr", f.Payload[tokens.IdentToken]("Name")),
		f.Production(primary, "Group", f.Term[tokens.LParenToken](), f.Child(expr, "Inner"), f.Term[tokens.RParenToken]()),
	))
}
