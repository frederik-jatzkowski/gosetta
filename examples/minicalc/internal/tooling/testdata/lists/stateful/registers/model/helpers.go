package registersmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/identified/model"
)

type Context struct{}

//golean:export
func InitialContext(_ identifiedmodel.Program) Context { return Context{} }

//golean:export
func LowerType(_ Context, node identifiedmodel.TypeDecl) lean.Result[ir.Decl, build.Diagnostics] {
	return lean.Ok[ir.Decl, build.Diagnostics](ir.MakeAlias(node.Name, ir.MakeScalar(node.ID)))
}

//golean:export
func LowerFunction(_ Context, node identifiedmodel.FnDecl) lean.Result[ir.Decl, build.Diagnostics] {
	return lean.Ok[ir.Decl, build.Diagnostics](ir.MakeAlias(node.Name, ir.MakeScalar(node.ID)))
}
