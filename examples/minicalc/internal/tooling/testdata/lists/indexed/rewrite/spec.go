//go:build gosetta

package rewrite

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/counts"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/rules"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(lengths.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(
		f.Rewrite(rules.Label),
		f.Rewrite(rules.Expr, counts.Spec(), lengths.Spec()),
	))
}
