package validation

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
)

type valid struct{}

func checkInitializer(stmt inferred.LetStmt) lean.Result[valid, CompileError] {
	if stmt.DeclaredType == inferred.TypeOf(stmt.Init) {
		return lean.Ok[valid, CompileError](valid{})
	}
	return lean.Err[valid](CompileError{Stage: "validation", Message: "initializer type does not match declaration"})
}
