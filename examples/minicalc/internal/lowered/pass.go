//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	loweredmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec maps MiniCalc's structured IR into stack instructions.
func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](optir.Spec(), ir.Spec())
	program := f.For[optir.Program]()
	noop := f.For[optir.Noop]()
	binding := f.For[optir.Let]()
	literal := f.For[optir.Literal]()
	reference := f.For[optir.Reference]()
	add := f.For[optir.Plus]()
	mul := f.For[optir.Times]()
	return f.Pass(loweredmodel.InitialContext,
		program.Build(ir.MakeProgram, program.Sequence(
			program.Splice[ir.Op](optir.Program.UseStatements),
			program.Child[lean.List[ir.Op]](optir.Program.UseFinal),
			program.Emit(loweredmodel.EmitHalt),
		)),
		noop.Sequence[ir.Op](),
		binding.Sequence(binding.Child[lean.List[ir.Op]](optir.Let.UseInit), binding.Emit(loweredmodel.StoreSlot)),
		literal.Sequence(literal.Emit(loweredmodel.EmitPush)),
		reference.Sequence(reference.Emit(loweredmodel.LoadSlot)),
		add.Sequence(
			add.Child[lean.List[ir.Op]](optir.Plus.UseLeft),
			add.Child[lean.List[ir.Op]](optir.Plus.UseRight),
			add.Emit(loweredmodel.EmitAdd),
		),
		mul.Sequence(
			mul.Child[lean.List[ir.Op]](optir.Times.UseLeft),
			mul.Child[lean.List[ir.Op]](optir.Times.UseRight),
			mul.Emit(loweredmodel.EmitMul),
		),
	)
}
