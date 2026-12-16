package mapped

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
)

type Context struct {
	Base   uint32
	Reject bool
}

func enterEntries(ctx Context, node annotated.Program) lean.Result[Context, CompileError] {
	if ctx.Reject {
		return lean.Err[Context](CompileError{Stage: "mapped", Message: "context rejected"})
	}
	return lean.Ok[Context, CompileError](Context{Base: ctx.Base + node.Key.ID, Reject: false})
}

func lowerDeclaration(ctx Context, node annotated.Declare) lean.Result[second.Entry, CompileError] {
	return lean.Ok[second.Entry, CompileError](second.MakeEntry(node.Name, ctx.Base+node.Key.ID))
}

func lowerReference(ctx Context, node annotated.Reference) lean.Result[second.Entry, CompileError] {
	if node.Name == "fail" {
		return lean.Err[second.Entry](CompileError{Stage: "mapped", Message: "reference rejected"})
	}
	return lean.Ok[second.Entry, CompileError](second.MakeEntry(node.Name, ctx.Base+node.Key.ID))
}
