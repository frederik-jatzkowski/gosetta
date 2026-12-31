//go:build gosetta

// Package registers lowers declarations to registers named by node IDs.
package registers

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/identified"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/identified/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/registers/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[registersmodel.Context](identified.Spec(), ir.Spec())
	program := f.For[identifiedmodel.ProgramNode]()
	return f.Pass(registersmodel.InitialContext,
		program.Build(ir.MakeModule, program.Child[lean.List[ir.Decl]](identifiedmodel.ProgramNode.UseDecls)),
		f.For[identifiedmodel.TypeDecl]().Compute(registersmodel.LowerType),
		f.For[identifiedmodel.FnDecl]().Compute(registersmodel.LowerFunction),
	)
}
