//go:build gosetta

// Package numbered converts integer literals, which the lexer and parser keep as text.
package numbered

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/numbered/convert"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/numbered/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(numberedtree.Spec(), syntax.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[syntax.IntLit]().Compute(convert.Integer),
	)).Abstract()
}
