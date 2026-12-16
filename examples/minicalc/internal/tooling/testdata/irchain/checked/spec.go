//go:build gosetta

package checked

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
	return gosetta.NewValidationPass(annotated.Spec()).
		Rule[annotated.Reference]().Check(checkReference).EndRule()
}
