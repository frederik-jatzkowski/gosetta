//go:build gosetta

package check

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/check/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(ir.Spec())
	return f.CollectingPass(f.Check(checkmodel.Constant), f.Check(checkmodel.Item))
}
