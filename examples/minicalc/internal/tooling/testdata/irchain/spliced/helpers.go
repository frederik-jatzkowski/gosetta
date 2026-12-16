package spliced

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
)

func makeProgram(entries lean.List[second.Entry]) second.Program {
	return second.MakeProgram(entries)
}

func emitDeclaration(_ EmptyContext, node annotated.Declare) lean.Result[second.Entry, CompileError] {
	return lean.Ok[second.Entry, CompileError](second.MakeEntry(node.Name, node.Key.ID))
}

func emitReference(_ EmptyContext, node annotated.Reference) lean.Result[second.Entry, CompileError] {
	return lean.Ok[second.Entry, CompileError](second.MakeEntry(node.Name, node.Key.ID))
}
