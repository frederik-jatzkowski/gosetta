package validation

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
)

type valid struct{}

func checkInitializer(stmt inferred.LetStmt) lean.Result[valid, syntax.CompileError] {
	if stmt.DeclaredType == inferred.TypeOf(stmt.Init) {
		return lean.Ok[valid, syntax.CompileError](valid{})
	}
	return lean.Err[valid](syntax.CompileError{Stage: "validation", Message: "initializer type does not match declaration"})
}
