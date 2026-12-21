package checkedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"
)

type valid struct{}

//golean:export
func CheckReference(node annotatedmodel.Reference) lean.Result[valid, build.Diagnostics] {
	if node.Name == "invalid" {
		return lean.Err[valid](build.SingleDiagnostic("checked", "checked.failure", node.Name))
	}
	return lean.Ok[valid, build.Diagnostics](valid{})
}
