package declaredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
)

//golean:export
func InferDeclaredType(node LetStmt) lean.Result[types.Type, build.Diagnostics] {
	if node.TypeName == "int" {
		return lean.Ok[types.Type, build.Diagnostics](types.Int)
	}
	return lean.Err[types.Type](lean.Cons(build.NewDiagnostic("declared", "declared.failure", "unknown declared type", node.Span), build.Diagnostics{}))
}
