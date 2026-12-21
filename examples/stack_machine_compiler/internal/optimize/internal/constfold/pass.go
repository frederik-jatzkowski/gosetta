//go:build gosetta

package constfold

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/optimize/internal/constfold/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(typed.Spec())
	return f.Pass(f.Driver(f.TopDown()), f.Rules(f.Rewrite(constfoldmodel.FoldExpr)))
}
