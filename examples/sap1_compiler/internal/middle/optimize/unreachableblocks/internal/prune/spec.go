//go:build gosetta

package prune

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/reachability"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/unreachableblocks/internal/prune/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(ssa.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.FromIndex(reachability.Spec(), prunemodel.PruneProgram)))
}
