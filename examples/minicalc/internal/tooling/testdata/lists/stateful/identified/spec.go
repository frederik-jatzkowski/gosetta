//go:build gosetta

// Package identified gives every node a unique ID.
package identified

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/identified/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/identified/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/slots"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.StatefulAttrSpec {
	f := gosetta.Attributes().StatefulPassFactory[uint64](identifiedtree.Spec(), slots.Spec())
	return f.Pass(identifiedmodel.First, f.Rule(identifiedmodel.Next))
}
