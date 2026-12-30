//go:build gosetta

package rewrite

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/rewrite/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(ir.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.Rewrite(rewritemodel.Constant), f.Rewrite(rewritemodel.Scalar)))
}
