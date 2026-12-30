//go:build gosetta

// Package lengths is an abstract attribute pass that publishes an index.
package lengths

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/lengths/measure"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/lengths/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(lengthstree.Spec(), resolved.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[resolvedmodel.Let]().Compute(measure.Let).IndexBy(resolvedmodel.Let.UseKey),
	)).Abstract()
}
