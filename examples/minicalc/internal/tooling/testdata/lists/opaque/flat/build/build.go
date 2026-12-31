package build

import (
	"fmt"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	diagnostics "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
)

type Context struct{}

//golean:export
func InitialContext(lengthsmodel.Program) Context { return Context{} }

// Module describes the first binding and the number of declarations.
//
//golean:opaque
func Module(_ Context, table bindingsmodel.DefTable, index lengthsmodel.AttributeIndex, decls lean.List[lengthsmodel.Decl]) lean.Result[ir.Module, diagnostics.Diagnostics] {
	key := bindingsmodel.Key{ID: 0}
	count := lean.FoldList(decls, 0, func(_ lengthsmodel.Decl, n int) int { return n + 1 })
	name := fmt.Sprintf("%s:%d:%d", table.Lookup(key).UnwrapOr(bindingsmodel.Binding{}).Name, index.Lookup(key).UnwrapOr(0), count)
	return lean.Ok[ir.Module, diagnostics.Diagnostics](ir.MakeModule(lean.Cons(ir.MakeAlias(name, ir.MakeScalar(1)), lean.List[ir.Decl]{})))
}
