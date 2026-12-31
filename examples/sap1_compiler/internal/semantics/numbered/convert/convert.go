// Package convert uses strconv, so its helpers are opaque to Lean.
package convert

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/numbered/model"
)

//golean:opaque
func Integer(node numberedmodel.IntLit) lean.Result[int64, build.Diagnostics] {
	value, err := strconv.ParseInt(node.Text, 10, 64)
	if err != nil {
		return lean.Err[int64](lean.Cons(build.NewDiagnostic("type", "literal_range", "integer literal must be in 0..255", node.Span), build.Diagnostics{}))
	}
	return lean.Ok[int64, build.Diagnostics](value)
}
