// Package convert is ordinary Go that go-lean does not model.
package convert

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered/model"
)

func Integer(node numberedmodel.IntLit) lean.Result[int64, build.Diagnostics] {
	value, err := strconv.ParseInt(node.Text, 10, 64)
	if err != nil {
		return lean.Err[int64](lean.Cons(build.NewDiagnostic("numbered", "numbered.range", "integer literal does not fit in 64 bits", node.Span), build.Diagnostics{}))
	}
	return lean.Ok[int64, build.Diagnostics](value)
}
