//go:build gosetta

package structured

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/structured/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.NewLowerPassFactory[structuredmodel.Context, structuredmodel.CompileError](inferred.Spec(), optir.Spec())
	program := f.For[inferredmodel.ProgramNode]()
	empty := f.For[inferredmodel.EmptyStatements]()
	more := f.For[inferredmodel.MoreStatements]()
	binding := f.For[inferredmodel.LetStmt]()
	lit := f.For[inferredmodel.IntLit]()
	ref := f.For[inferredmodel.VarExpr]()
	add := f.For[inferredmodel.AddExpr]()
	mul := f.For[inferredmodel.MulExpr]()
	group := f.For[inferredmodel.GroupExpr]()
	return f.Pass(
		program.Build(optir.MakeProgram, program.Child[lean.List[optir.Stmt]](inferredmodel.ProgramNode.UseStatements),
			program.Child[optir.Expr](inferredmodel.ProgramNode.UseFinal)),
		empty.Sequence[optir.Stmt](),
		more.Call(structuredmodel.Prepend, more.Child[optir.Stmt](inferredmodel.MoreStatements.UseHead),
			more.Child[lean.List[optir.Stmt]](inferredmodel.MoreStatements.UseTail)),
		binding.Build(optir.MakeLet, binding.Field(inferredmodel.LetStmt.UseDefKey), binding.Child[optir.Expr](inferredmodel.LetStmt.UseInit)),
		lit.Build(optir.MakeLiteral, lit.Field(inferredmodel.IntLit.UseValue)),
		ref.Build(optir.MakeReference, ref.Field(inferredmodel.VarExpr.UseDefKey)),
		add.Build(optir.MakePlus, add.Child[optir.Expr](inferredmodel.AddExpr.UseLeft), add.Child[optir.Expr](inferredmodel.AddExpr.UseRight)),
		mul.Build(optir.MakeTimes, mul.Child[optir.Expr](inferredmodel.MulExpr.UseLeft), mul.Child[optir.Expr](inferredmodel.MulExpr.UseRight)),
		group.Child[optir.Expr](inferredmodel.GroupExpr.UseInner),
	)
}

func Stages() []gosetta.Stage {
	return append(validation.Stages(), optir.Stage(), gosetta.Stage{
		Name: "structured", Package: "structured", DependsOn: []string{"inferred", "validation", "optir", "syntax"}, Builder: Spec(),
	})
}
