//go:build gosetta

package numberedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved/tree"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[int64] {
	f := gosetta.Attributes().TreeFactory[int64]()
	return f.From(resolvedtree.Spec(), "Value", f.On[resolvedmodel.IntLit]())
}
