//go:build gosetta

package fromsource

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/fromsource/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[fromsourcemodel.Context](syntax.Spec(), first.Spec())
	programNode := f.For[syntax.ProgramNode]()
	emptyStatements := f.For[syntax.EmptyStatements]()
	moreStatements := f.For[syntax.MoreStatements]()
	letStmt := f.For[syntax.LetStmt]()
	intLit := f.For[syntax.IntLit]()
	varExpr := f.For[syntax.VarExpr]()
	addExpr := f.For[syntax.AddExpr]()
	mulExpr := f.For[syntax.MulExpr]()
	groupExpr := f.For[syntax.GroupExpr]()
	return f.Pass(fromsourcemodel.InitialContext,
		programNode.Build(first.MakeProgram, programNode.Sequence(
			programNode.Child[lean.List[first.Entry]](syntax.ProgramNode.UseStatements),
			programNode.Child[lean.List[first.Entry]](syntax.ProgramNode.UseFinal),
		)),
		emptyStatements.Sequence[first.Entry](),
		moreStatements.Sequence(
			moreStatements.Child[lean.List[first.Entry]](syntax.MoreStatements.UseHead),
			moreStatements.Child[lean.List[first.Entry]](syntax.MoreStatements.UseTail),
		),
		letStmt.Sequence(letStmt.Emit(fromsourcemodel.EmitDeclaration)),
		intLit.Sequence[first.Entry](),
		varExpr.Sequence(varExpr.Emit(fromsourcemodel.EmitReference)),
		addExpr.Sequence(
			addExpr.Child[lean.List[first.Entry]](syntax.AddExpr.UseLeft),
			addExpr.Child[lean.List[first.Entry]](syntax.AddExpr.UseRight),
		),
		mulExpr.Sequence(
			mulExpr.Child[lean.List[first.Entry]](syntax.MulExpr.UseLeft),
			mulExpr.Child[lean.List[first.Entry]](syntax.MulExpr.UseRight),
		),
		groupExpr.Child[lean.List[first.Entry]](syntax.GroupExpr.UseInner),
	)
}
