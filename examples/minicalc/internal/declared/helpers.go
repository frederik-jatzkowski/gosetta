package declared

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
)

func inferDeclaredType(node LetStmt) lean.Result[types.Type, syntax.CompileError] {
	if node.TypeName == "int" {
		return lean.Ok[types.Type, syntax.CompileError](types.Int)
	}
	return lean.Err[types.Type](syntax.CompileError{Stage: "declared", Message: "unknown declared type"})
}
