package mappedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
)

type Context struct {
	Base   uint32
	Reject bool
}

//golean:export
func EnterEntries(ctx Context, node annotatedmodel.Program) lean.Result[Context, CompileError] {
	if ctx.Reject {
		return lean.Err[Context](CompileError{Stage: "mapped", Message: "context rejected"})
	}
	return lean.Ok[Context, CompileError](Context{Base: ctx.Base + node.Key.ID, Reject: false})
}

//golean:export
func LowerDeclaration(ctx Context, node annotatedmodel.Declare) lean.Result[second.Entry, CompileError] {
	return lean.Ok[second.Entry, CompileError](second.MakeEntry(node.Name, ctx.Base+node.Key.ID))
}

//golean:export
func LowerReference(ctx Context, node annotatedmodel.Reference) lean.Result[second.Entry, CompileError] {
	if node.Name == "fail" {
		return lean.Err[second.Entry](CompileError{Stage: "mapped", Message: "reference rejected"})
	}
	return lean.Ok[second.Entry, CompileError](second.MakeEntry(node.Name, ctx.Base+node.Key.ID))
}
