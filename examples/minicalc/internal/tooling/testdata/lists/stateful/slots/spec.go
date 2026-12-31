//go:build gosetta

// Package slots gives equal numbers the same slot. Its state is a record.
package slots

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/slots/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/slots/tree"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.StatefulAttrSpec {
	f := gosetta.Attributes().StatefulPassFactory[slotsmodel.Pool](slotstree.Spec(), numbered.Spec())
	return f.Pass(slotsmodel.Empty, f.Rules(
		f.For[numberedmodel.Number]().Compute(slotsmodel.AssignSlot),
		f.For[numberedmodel.FnDecl]().Compute(slotsmodel.CountSlots),
	))
}
