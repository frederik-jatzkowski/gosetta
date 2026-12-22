//go:build gosetta

package fold

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/constantbranchfolding/internal/fold/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(ssa.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.Rewrite(foldmodel.FoldBlock)))
}
