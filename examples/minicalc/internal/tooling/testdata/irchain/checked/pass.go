//go:build gosetta

package checked

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/checked/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
	f := gosetta.NewValidationPassFactory[checkedmodel.CompileError](annotated.Spec())
	return f.Pass(
		f.Check(checkedmodel.CheckReference),
	)
}
