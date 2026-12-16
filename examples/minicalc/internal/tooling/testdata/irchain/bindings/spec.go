//go:build gosetta

package bindings

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.DefSpec {
	return gosetta.NewDefPass(first.Spec()).
		IndependentScope[first.Program]().
		Declare[first.Declare](first.Declare.UseName).VisibleAfter[first.Declare]().EndDeclare()
}
