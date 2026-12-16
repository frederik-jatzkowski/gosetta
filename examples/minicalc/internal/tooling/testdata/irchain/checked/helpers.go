package checked

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
)

type valid struct{}

func checkReference(node annotated.Reference) lean.Result[valid, CompileError] {
	if node.Name == "invalid" {
		return lean.Err[valid](CompileError{Stage: "checked", Message: node.Name})
	}
	return lean.Ok[valid, CompileError](valid{})
}
