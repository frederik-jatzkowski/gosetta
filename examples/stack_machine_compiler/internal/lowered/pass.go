//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/lowered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec emits binary operands right before left for the VM's pop order.
func Spec() *gosetta.LowerSpec {
	f := gosetta.NewLowerPassFactory[loweredmodel.Context, loweredmodel.CompileError](typed.Spec(), ir.Spec())
	programNode := f.For[typedmodel.ProgramNode]()
	intLit := f.For[typedmodel.IntLit]()
	trueLit := f.For[typedmodel.TrueLit]()
	falseLit := f.For[typedmodel.FalseLit]()
	addExpr := f.For[typedmodel.AddExpr]()
	subExpr := f.For[typedmodel.SubExpr]()
	eqExpr := f.For[typedmodel.EqExpr]()
	ltExpr := f.For[typedmodel.LtExpr]()
	andExpr := f.For[typedmodel.AndExpr]()
	notExpr := f.For[typedmodel.NotExpr]()
	return f.Pass(
		programNode.Build(ir.MakeProgram, programNode.Sequence(
			programNode.Child[lean.List[ir.Op]](typedmodel.ProgramNode.UseExpression),
			programNode.Emit(loweredmodel.EmitHalt),
		)),
		intLit.Sequence(intLit.Emit(loweredmodel.EmitU8)),
		trueLit.Sequence(trueLit.Emit(loweredmodel.EmitTrue)),
		falseLit.Sequence(falseLit.Emit(loweredmodel.EmitFalse)),
		addExpr.Sequence(
			addExpr.Child[lean.List[ir.Op]](typedmodel.AddExpr.UseRight),
			addExpr.Child[lean.List[ir.Op]](typedmodel.AddExpr.UseLeft),
			addExpr.Emit(loweredmodel.EmitAdd),
		),
		subExpr.Sequence(
			subExpr.Child[lean.List[ir.Op]](typedmodel.SubExpr.UseRight),
			subExpr.Child[lean.List[ir.Op]](typedmodel.SubExpr.UseLeft),
			subExpr.Emit(loweredmodel.EmitSub),
		),
		eqExpr.Sequence(
			eqExpr.Child[lean.List[ir.Op]](typedmodel.EqExpr.UseRight),
			eqExpr.Child[lean.List[ir.Op]](typedmodel.EqExpr.UseLeft),
			eqExpr.Emit(loweredmodel.EmitEq),
		),
		ltExpr.Sequence(
			ltExpr.Child[lean.List[ir.Op]](typedmodel.LtExpr.UseRight),
			ltExpr.Child[lean.List[ir.Op]](typedmodel.LtExpr.UseLeft),
			ltExpr.Emit(loweredmodel.EmitLt),
		),
		andExpr.Sequence(
			andExpr.Child[lean.List[ir.Op]](typedmodel.AndExpr.UseRight),
			andExpr.Child[lean.List[ir.Op]](typedmodel.AndExpr.UseLeft),
			andExpr.Emit(loweredmodel.EmitAnd),
		),
		notExpr.Sequence(notExpr.Child[lean.List[ir.Op]](typedmodel.NotExpr.UseOperand), notExpr.Emit(loweredmodel.EmitNot)),
	)
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "lowered", Package: "lowered", Builder: Spec(), DependsOn: []string{"typed", "ir", "syntax"}}
}
