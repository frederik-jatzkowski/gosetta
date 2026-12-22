//go:build gosetta

package promote

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/staticoperands/internal/promote/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(ssa.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.Rewrite(promotemodel.RewriteProgram)))
}
