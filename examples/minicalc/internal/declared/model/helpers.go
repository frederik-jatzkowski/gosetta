package declaredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
)

//golean:export
func InferDeclaredType(node LetStmt) lean.Result[types.Type, CompileError] {
	if node.TypeName == "int" {
		return lean.Ok[types.Type, CompileError](types.Int)
	}
	return lean.Err[types.Type](CompileError{Stage: "declared", Message: "unknown declared type"})
}
