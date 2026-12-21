package mappedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
)

type Context struct {
	Base   uint32
	Reject bool
}

//golean:export
func EnterEntries(ctx Context, node annotatedmodel.Program) lean.Result[Context, build.Diagnostics] {
	if ctx.Reject {
		return lean.Err[Context](build.SingleDiagnostic("mapped", "mapped.failure", "context rejected"))
	}
	return lean.Ok[Context, build.Diagnostics](Context{Base: ctx.Base + node.Key.ID, Reject: false})
}

//golean:export
func LowerDeclaration(ctx Context, node annotatedmodel.Declare) lean.Result[second.Entry, build.Diagnostics] {
	return lean.Ok[second.Entry, build.Diagnostics](second.MakeEntry(node.Name, ctx.Base+node.Key.ID))
}

//golean:export
func LowerReference(ctx Context, node annotatedmodel.Reference) lean.Result[second.Entry, build.Diagnostics] {
	if node.Name == "fail" {
		return lean.Err[second.Entry](build.SingleDiagnostic("mapped", "mapped.failure", "reference rejected"))
	}
	return lean.Ok[second.Entry, build.Diagnostics](second.MakeEntry(node.Name, ctx.Base+node.Key.ID))
}

//golean:export
func InitialContext(program annotatedmodel.Program) Context {
	return Context{Base: 10, Reject: program.Key.ID == 999}
}
