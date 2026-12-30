//go:build gosetta

// Package numbered converts integer literals, which the lexer and parser keep as text.
package numbered

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/numbered/convert"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/numbered/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(numberedtree.Spec(), resolved.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[resolvedmodel.IntLit]().Compute(convert.Integer),
	)).Abstract()
}
