package splicedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
)

type Context struct{}

//golean:export
func MakeProgram(entries lean.List[second.Entry]) second.Program {
	return second.MakeProgram(entries)
}

//golean:export
func EmitDeclaration(_ Context, node annotatedmodel.Declare) lean.Result[second.Entry, build.Diagnostics] {
	return lean.Ok[second.Entry, build.Diagnostics](second.MakeEntry(node.Name, node.Key.ID))
}

//golean:export
func EmitReference(_ Context, node annotatedmodel.Reference) lean.Result[second.Entry, build.Diagnostics] {
	return lean.Ok[second.Entry, build.Diagnostics](second.MakeEntry(node.Name, node.Key.ID))
}

//golean:export
func InitialContext(_ annotatedmodel.Program) Context { return Context{} }
