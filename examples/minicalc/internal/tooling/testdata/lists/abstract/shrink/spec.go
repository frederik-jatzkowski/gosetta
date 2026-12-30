//go:build gosetta

// Package shrink is an abstract transform that reads an index.
package shrink

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/lengths"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/shrink/replace"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(lengths.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.FromIndex(lengths.Spec(), replace.Expr))).Abstract()
}
