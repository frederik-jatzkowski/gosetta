package validationmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	inferred "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
)

type Valid struct{}

//golean:export
func CheckInitializer(stmt inferred.LetStmt) lean.Result[Valid, CompileError] {
	if stmt.DeclaredType == inferred.TypeOf(stmt.Init) {
		return lean.Ok[Valid, CompileError](Valid{})
	}
	return lean.Err[Valid](CompileError{Stage: "validation", Message: "initializer type does not match declaration"})
}
