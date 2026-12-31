package issue

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model"
)

type Counter struct{ Next int }

type Step struct {
	Attribute string
	State     Counter
}

//golean:export
func First(resolvedmodel.Program) Counter { return Counter{Next: 1} }

//golean:opaque
func Next(counter Counter) lean.Result[Step, build.Diagnostics] {
	return lean.Ok[Step, build.Diagnostics](Step{Attribute: strconv.Itoa(counter.Next), State: Counter{Next: counter.Next + 1}})
}
