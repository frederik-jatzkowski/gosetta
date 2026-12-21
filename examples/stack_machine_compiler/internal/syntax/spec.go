//go:build gosetta

package syntax

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	program := f.NonTerminal("Program")
	expr := f.NonTerminal("Expr")
	return f.Spec(program, f.Productions(
		f.Production(program, "ProgramNode",
			f.Child(expr, "Expression"),
		),
		f.Production(expr, "IntLit",
			f.Payload[tokens.IntToken]("Value"),
		),
		f.Production(expr, "TrueLit",
			f.Term[tokens.TrueToken](),
		),
		f.Production(expr, "FalseLit",
			f.Term[tokens.FalseToken](),
		),
		f.Production(expr, "AddExpr",
			f.Term[tokens.AddToken](),
			f.Child(expr, "Left"),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "SubExpr",
			f.Term[tokens.SubToken](),
			f.Child(expr, "Left"),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "EqExpr",
			f.Term[tokens.EqToken](),
			f.Child(expr, "Left"),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "LtExpr",
			f.Term[tokens.LtToken](),
			f.Child(expr, "Left"),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "AndExpr",
			f.Term[tokens.AndToken](),
			f.Child(expr, "Left"),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "NotExpr",
			f.Term[tokens.NotToken](),
			f.Child(expr, "Operand"),
		),
	),
	)
}
