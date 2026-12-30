package validationmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	inferred "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
)

type Valid struct{}

//golean:export
func CheckInitializer(stmt inferred.LetStmt) lean.Result[Valid, build.Diagnostics] {
	if stmt.DeclaredType == inferred.TypeOf(stmt.Init) {
		return lean.Ok[Valid, build.Diagnostics](Valid{})
	}
	return lean.Err[Valid](lean.Cons(build.NewDiagnostic("validation", "validation.failure", "initializer type does not match declaration", stmt.Span), build.Diagnostics{}))
}
