package firstcheckmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax"
)

//golean:export
func Number(node syntax.Number) lean.Result[bool, build.Diagnostics] {
	if node.Value > 100 {
		return lean.Err[bool](lean.Cons(build.NewDiagnostic("firstcheck", "firstcheck.large", "large number", node.Span), build.Diagnostics{}))
	}
	return lean.Ok[bool, build.Diagnostics](true)
}
