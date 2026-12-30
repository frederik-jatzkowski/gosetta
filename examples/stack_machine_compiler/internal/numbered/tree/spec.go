//go:build gosetta

package numberedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[int64] {
	f := gosetta.Attributes().TreeFactory[int64]()
	return f.From(syntax.Spec(), "Value", f.On[syntax.IntLit]())
}
