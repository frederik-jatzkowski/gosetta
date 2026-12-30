package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/model"
)

type Context struct{ Target bindingsmodel.Key }

//golean:export
func InitialContext(_ numberedmodel.Program) Context {
	return Context{Target: bindingsmodel.Key{ID: 0}}
}

//golean:export
func EnterLet(_ Context, node numberedmodel.Let) lean.Result[Context, build.Diagnostics] {
	return lean.Ok[Context, build.Diagnostics](Context{Target: node.Key})
}

//golean:export
func LowerScalar(_ Context, _ numberedmodel.ScalarType) lean.Result[ir.Type, build.Diagnostics] {
	return lean.Ok[ir.Type, build.Diagnostics](ir.MakeScalar(8))
}

//golean:export
func LowerNumber(_ Context, node numberedmodel.Number) lean.Result[ir.Value, build.Diagnostics] {
	if node.Value == 13 {
		return lean.Err[ir.Value](lean.Cons(build.NewDiagnostic("lowered", "lowered.unlucky", "unlucky number", node.Span), build.Diagnostics{}))
	}
	return lean.Ok[ir.Value, build.Diagnostics](ir.MakeConstant(node.Value))
}

//golean:export
func LowerVariable(_ Context, node numberedmodel.Variable) lean.Result[ir.Value, build.Diagnostics] {
	return lean.Ok[ir.Value, build.Diagnostics](ir.MakeLoad(node.Key.ID))
}

//golean:export
func EmitDeclare(_ Context, node numberedmodel.Let) lean.Result[ir.Op, build.Diagnostics] {
	return lean.Ok[ir.Op, build.Diagnostics](ir.MakeDeclare(node.Key.ID))
}

//golean:export
func EmitBranch(_ Context, _ numberedmodel.If) lean.Result[ir.Op, build.Diagnostics] {
	return lean.Ok[ir.Op, build.Diagnostics](ir.MakeBranch())
}

//golean:export
func Assign(context Context, value ir.Value) lean.Result[lean.List[ir.Op], build.Diagnostics] {
	return single(ir.MakeAssign(context.Target.ID, value))
}

//golean:export
func Output(_ Context, values lean.List[ir.Value]) lean.Result[lean.List[ir.Op], build.Diagnostics] {
	return single(ir.MakeOutput(values))
}

//golean:export
func Labels(_ Context, names lean.List[string]) lean.Result[lean.List[ir.Op], build.Diagnostics] {
	return single(ir.MakeLabels(names))
}

func single(op ir.Op) lean.Result[lean.List[ir.Op], build.Diagnostics] {
	return lean.Ok[lean.List[ir.Op], build.Diagnostics](lean.Cons(op, lean.List[ir.Op]{}))
}
