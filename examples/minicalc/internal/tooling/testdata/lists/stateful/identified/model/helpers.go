package identifiedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/slots/model"
)

type Step struct{ Attribute, State uint64 }

//golean:export
func First(_ slotsmodel.Program) uint64 { return 1 }

//golean:export
func Next(id uint64) lean.Result[Step, build.Diagnostics] {
	return lean.Ok[Step, build.Diagnostics](Step{Attribute: id, State: id + 1})
}
