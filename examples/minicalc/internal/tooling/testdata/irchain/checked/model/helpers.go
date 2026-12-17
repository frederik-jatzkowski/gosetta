package checkedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"
)

type valid struct{}

//golean:export
func CheckReference(node annotatedmodel.Reference) lean.Result[valid, CompileError] {
	if node.Name == "invalid" {
		return lean.Err[valid](CompileError{Stage: "checked", Message: node.Name})
	}
	return lean.Ok[valid, CompileError](valid{})
}
