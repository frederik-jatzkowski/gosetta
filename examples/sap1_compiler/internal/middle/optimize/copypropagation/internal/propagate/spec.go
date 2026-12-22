//go:build gosetta

package propagate

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/copypropagation/internal/propagate/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(ssa.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.Rewrite(propagatemodel.RewriteProgram)))
}
