//go:build gosetta

package fromsource

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	return gosetta.NewLowerPass[struct{}](syntax.Spec(), first.Spec()).
		Rule[syntax.ProgramNode]().Build(first.MakeProgram).Sequence().
		Child(syntax.ProgramNode.UseStatements).Child(syntax.ProgramNode.UseFinal).
		EndSequence().EndBuild().EndRule().
		Rule[syntax.EmptyStatements]().Sequence().EndSequence().EndRule().
		Rule[syntax.MoreStatements]().Sequence().Child(syntax.MoreStatements.UseHead).
		Child(syntax.MoreStatements.UseTail).EndSequence().EndRule().
		Rule[syntax.LetStmt]().Sequence().Emit(emitDeclaration).EndSequence().EndRule().
		Rule[syntax.IntLit]().Sequence().EndSequence().EndRule().
		Rule[syntax.VarExpr]().Sequence().Emit(emitReference).EndSequence().EndRule().
		Rule[syntax.AddExpr]().Sequence().Child(syntax.AddExpr.UseLeft).
		Child(syntax.AddExpr.UseRight).EndSequence().EndRule().
		Rule[syntax.MulExpr]().Sequence().Child(syntax.MulExpr.UseLeft).
		Child(syntax.MulExpr.UseRight).EndSequence().EndRule().
		Rule[syntax.GroupExpr]().Child(syntax.GroupExpr.UseInner).EndRule()
}
