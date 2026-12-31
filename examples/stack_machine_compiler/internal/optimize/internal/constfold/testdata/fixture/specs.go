//go:build gosetta

package fixture

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/optimize/internal/constfold/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func TopDown() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(typed.Spec())
	return f.Pass(f.Driver(f.TopDown()), f.Rules(f.Rewrite(constfoldmodel.FoldExpr)))
}

func BottomUp() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(typed.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.Rewrite(constfoldmodel.FoldExpr)))
}
