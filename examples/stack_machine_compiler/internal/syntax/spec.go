//go:build gosetta

package syntax

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.SyntaxSpec {
	program := gosetta.NonTerminal("Program")
	expr := gosetta.NonTerminal("Expr")
	return gosetta.NewSyntaxSpec().Start(program).
		Production(program).Child(expr, "Expression").As("ProgramNode").EndProduction().
		Production(expr).Payload[tokens.IntToken]("Value").As("IntLit").EndProduction().
		Production(expr).Term[tokens.TrueToken]().As("TrueLit").EndProduction().
		Production(expr).Term[tokens.FalseToken]().As("FalseLit").EndProduction().
		Production(expr).Term[tokens.AddToken]().Child(expr, "Left").Child(expr, "Right").As("AddExpr").EndProduction().
		Production(expr).Term[tokens.SubToken]().Child(expr, "Left").Child(expr, "Right").As("SubExpr").EndProduction().
		Production(expr).Term[tokens.EqToken]().Child(expr, "Left").Child(expr, "Right").As("EqExpr").EndProduction().
		Production(expr).Term[tokens.LtToken]().Child(expr, "Left").Child(expr, "Right").As("LtExpr").EndProduction().
		Production(expr).Term[tokens.AndToken]().Child(expr, "Left").Child(expr, "Right").As("AndExpr").EndProduction().
		Production(expr).Term[tokens.NotToken]().Child(expr, "Operand").As("NotExpr").EndProduction()
}
