//go:build gosetta

package constfold

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/constfold/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.NewTransformPassFactory(typed.Spec())
	return f.Pass(f.Driver(f.TopDown()), f.Rules(f.Rewrite(constfoldmodel.FoldExpr)))
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "constfold", Package: "constfold", Builder: Spec(), DependsOn: []string{"typed"}}
}
