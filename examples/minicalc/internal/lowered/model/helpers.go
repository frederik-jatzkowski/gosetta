package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
)

type Context struct{}

//golean:export
func EmitHalt(_ Context, _ optir.Program) lean.Result[ir.Op, build.Diagnostics] {
	return lean.Ok[ir.Op, build.Diagnostics](ir.MakeHalt())
}

//golean:export
func EmitAdd(_ Context, _ optir.Plus) lean.Result[ir.Op, build.Diagnostics] {
	return lean.Ok[ir.Op, build.Diagnostics](ir.MakeAdd())
}

//golean:export
func EmitMul(_ Context, _ optir.Times) lean.Result[ir.Op, build.Diagnostics] {
	return lean.Ok[ir.Op, build.Diagnostics](ir.MakeMul())
}

//golean:export
func EmitPush(_ Context, node optir.Literal) lean.Result[ir.Op, build.Diagnostics] {
	return lean.Ok[ir.Op, build.Diagnostics](ir.MakePush(node.Value))
}

//golean:export
func LoadSlot(_ Context, node optir.Reference) lean.Result[ir.Op, build.Diagnostics] {
	return lean.Ok[ir.Op, build.Diagnostics](ir.MakeLoad(node.DefKey.ID))
}

//golean:export
func StoreSlot(_ Context, node optir.Let) lean.Result[ir.Op, build.Diagnostics] {
	return lean.Ok[ir.Op, build.Diagnostics](ir.MakeStore(node.DefKey.ID))
}

//golean:export
func InitialContext(_ optir.Program) Context { return Context{} }
