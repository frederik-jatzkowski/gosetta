//go:build gosetta

package all

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/counts"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/rules"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(lengths.Spec())
	return f.CollectingPass(
		f.Check(rules.Seven),
		f.Check(rules.Short, lengths.Spec()),
		f.Check(rules.Unused, counts.Spec(), lengths.Spec()),
	)
}
