//go:build gosetta

package resolvedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[bindingsmodel.Key] {
	f := gosetta.Attributes().TreeFactory[bindingsmodel.Key]()
	return f.From(syntax.Spec(), "Key", f.On[syntax.Let](), f.On[syntax.Variable]())
}
