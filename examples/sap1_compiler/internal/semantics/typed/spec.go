//go:build gosetta

package typed

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typed/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[typedmodel.Context](hints.Spec(), typedir.Spec())
	programNode := f.For[hintsmodel.ProgramNode]()
	blockNode := f.For[hintsmodel.BlockNode]()
	emptyStatements := f.For[hintsmodel.EmptyStatements]()
	moreStatements := f.For[hintsmodel.MoreStatements]()
	letStmt := f.For[hintsmodel.LetStmt]()
	assignStmt := f.For[hintsmodel.AssignStmt]()
	printStmt := f.For[hintsmodel.PrintStmt]()
	ifStmt := f.For[hintsmodel.IfStmt]()
	ifElseStmt := f.For[hintsmodel.IfElseStmt]()
	whileStmt := f.For[hintsmodel.WhileStmt]()
	returnStmt := f.For[hintsmodel.ReturnStmt]()
	expression := f.For[hintsmodel.Expression]()
	andBase := f.For[hintsmodel.AndBase]()
	andBinary := f.For[hintsmodel.AndBinary]()
	cmpBase := f.For[hintsmodel.CmpBase]()
	equal := f.For[hintsmodel.Equal]()
	notEqual := f.For[hintsmodel.NotEqual]()
	less := f.For[hintsmodel.Less]()
	addBase := f.For[hintsmodel.AddBase]()
	add := f.For[hintsmodel.Add]()
	sub := f.For[hintsmodel.Sub]()
	unaryBase := f.For[hintsmodel.UnaryBase]()
	negate := f.For[hintsmodel.Negate]()
	intLit := f.For[hintsmodel.IntLit]()
	oversizeIntLit := f.For[hintsmodel.OversizeIntLit]()
	trueLit := f.For[hintsmodel.TrueLit]()
	falseLit := f.For[hintsmodel.FalseLit]()
	varExpr := f.For[hintsmodel.VarExpr]()
	group := f.For[hintsmodel.Group]()
	return f.Pass(typedmodel.InitialContext,
		programNode.Call(typedmodel.MakeProgram, programNode.Child[typedir.Block](hintsmodel.ProgramNode.UseBody)),
		blockNode.Child[typedir.Block](hintsmodel.BlockNode.UseStatements),
		emptyStatements.Compute(typedmodel.EmptyBlock),
		moreStatements.Call(typedmodel.Prepend,
			moreStatements.Child[typedir.Stmt](hintsmodel.MoreStatements.UseHead),
			moreStatements.WithContext(moreStatements.Child[typedir.Block](hintsmodel.MoreStatements.UseTail), typedmodel.AfterStatement),
		),
		letStmt.Build(typedir.MakeLet, letStmt.Field(hintsmodel.LetStmt.UseDefKey), letStmt.Child[typedir.Expr](hintsmodel.LetStmt.UseInit)),
		assignStmt.Call(typedmodel.CheckAssignment, assignStmt.Field(hintsmodel.AssignStmt.UseDefKey), assignStmt.Child[typedir.Expr](hintsmodel.AssignStmt.UseValue)),
		printStmt.Call(typedmodel.CheckPrint, printStmt.Child[typedir.Expr](hintsmodel.PrintStmt.UseValue)),
		ifStmt.Call(typedmodel.CheckIf, ifStmt.Child[typedir.Expr](hintsmodel.IfStmt.UseCondition), ifStmt.Child[typedir.Block](hintsmodel.IfStmt.UseThen)),
		ifElseStmt.Call(typedmodel.CheckIfElse, ifElseStmt.Child[typedir.Expr](hintsmodel.IfElseStmt.UseCondition), ifElseStmt.Child[typedir.Block](hintsmodel.IfElseStmt.UseThen), ifElseStmt.Child[typedir.Block](hintsmodel.IfElseStmt.UseElse)),
		whileStmt.Call(typedmodel.CheckWhile, whileStmt.Child[typedir.Expr](hintsmodel.WhileStmt.UseCondition), whileStmt.Child[typedir.Block](hintsmodel.WhileStmt.UseBody)),
		returnStmt.Build(typedir.MakeReturn),
		expression.Child[typedir.Expr](hintsmodel.Expression.UseInner),
		andBase.Child[typedir.Expr](hintsmodel.AndBase.UseInner),
		cmpBase.Child[typedir.Expr](hintsmodel.CmpBase.UseInner),
		addBase.Child[typedir.Expr](hintsmodel.AddBase.UseInner),
		unaryBase.Child[typedir.Expr](hintsmodel.UnaryBase.UseInner),
		group.Child[typedir.Expr](hintsmodel.Group.UseInner),
		andBinary.Call(typedmodel.CheckAnd, andBinary.Child[typedir.Expr](hintsmodel.AndBinary.UseLeft), andBinary.Child[typedir.Expr](hintsmodel.AndBinary.UseRight)),
		equal.Call(typedmodel.CheckEqual, equal.Child[typedir.Expr](hintsmodel.Equal.UseLeft), equal.Child[typedir.Expr](hintsmodel.Equal.UseRight)),
		notEqual.Call(typedmodel.CheckNotEqual, notEqual.Child[typedir.Expr](hintsmodel.NotEqual.UseLeft), notEqual.Child[typedir.Expr](hintsmodel.NotEqual.UseRight)),
		less.Call(typedmodel.CheckLess, less.Child[typedir.Expr](hintsmodel.Less.UseLeft), less.Child[typedir.Expr](hintsmodel.Less.UseRight)),
		add.Call(typedmodel.CheckAdd, add.Child[typedir.Expr](hintsmodel.Add.UseLeft), add.Child[typedir.Expr](hintsmodel.Add.UseRight)),
		sub.Call(typedmodel.CheckSub, sub.Child[typedir.Expr](hintsmodel.Sub.UseLeft), sub.Child[typedir.Expr](hintsmodel.Sub.UseRight)),
		negate.Call(typedmodel.CheckNot, negate.Child[typedir.Expr](hintsmodel.Negate.UseOperand)),
		intLit.Compute(typedmodel.CheckInteger),
		oversizeIntLit.Compute(typedmodel.RejectOversizeInteger),
		trueLit.Compute(typedmodel.MakeTrue),
		falseLit.Compute(typedmodel.MakeFalse),
		varExpr.Compute(typedmodel.CheckReference),
	)
}
