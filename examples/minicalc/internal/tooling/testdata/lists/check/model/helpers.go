package checkmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
)

//golean:export
func Constant(node ir.Constant) lean.Result[bool, build.Diagnostics] {
	if node.Value == 7 {
		return lean.Err[bool](build.SingleDiagnostic("check", "check.constant", "seven"))
	}
	return lean.Ok[bool, build.Diagnostics](true)
}

//golean:export
func Item(node ir.Item) lean.Result[bool, build.Diagnostics] {
	if node.Name == "bad" {
		return lean.Err[bool](build.SingleDiagnostic("check", "check.item", "bad item"))
	}
	return lean.Ok[bool, build.Diagnostics](true)
}
