//go:build gosetta

// Package flat is an abstract lowering that reads a table and an index.
package flat

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/flat/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/lengths"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/lengths/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[build.Context](lengths.Spec(), ir.Spec())
	program := f.For[lengthsmodel.ProgramNode]()
	return f.Pass(build.InitialContext,
		program.Call(build.Module, program.TableValue(bindings.Spec()), program.IndexValue(lengths.Spec()), program.Field(lengthsmodel.ProgramNode.UseDecls)),
	).Abstract()
}
