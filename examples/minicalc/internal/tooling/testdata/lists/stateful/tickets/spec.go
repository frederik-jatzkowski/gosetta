//go:build gosetta

// Package tickets is a stateful pass with an opaque helper.
package tickets

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/tickets/issue"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/tickets/tree"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.StatefulAttrSpec {
	f := gosetta.Attributes().StatefulPassFactory[issue.Counter](ticketstree.Spec(), resolved.Spec())
	return f.Pass(issue.First, f.Rule(issue.Next))
}
