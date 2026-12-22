//go:build gosetta

package sitestree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[uint64] {
	f := gosetta.Attributes().TreeFactory[uint64]()
	return f.From(typedir.Spec(), "Width",
		f.On[typedir.Program](),
		f.On[typedir.Let](),
		f.On[typedir.Assign](),
		f.On[typedir.Print](),
		f.On[typedir.If](),
		f.On[typedir.While](),
		f.On[typedir.Return](),
		f.On[typedir.Integer](),
		f.On[typedir.Boolean](),
		f.On[typedir.Reference](),
		f.On[typedir.Add](),
		f.On[typedir.Sub](),
		f.On[typedir.Equal](),
		f.On[typedir.NotEqual](),
		f.On[typedir.Less](),
		f.On[typedir.And](),
		f.On[typedir.Not](),
	)
}
