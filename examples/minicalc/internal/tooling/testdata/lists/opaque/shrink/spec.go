//go:build gosetta

// Package shrink is a transform with an opaque helper that reads an index.
package shrink

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/shrink/replace"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(lengths.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.FromIndex(lengths.Spec(), replace.Expr)))
}
