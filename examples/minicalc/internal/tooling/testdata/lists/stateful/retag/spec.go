//go:build gosetta

// Package retag is an abstract transform that uses the tickets.
package retag

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/retag/replace"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/tickets"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(tickets.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.Rewrite(replace.Expr))).Abstract()
}
