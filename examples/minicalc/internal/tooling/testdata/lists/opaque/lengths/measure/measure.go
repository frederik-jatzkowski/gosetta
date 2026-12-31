package measure

import (
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model"
)

//golean:opaque
func Let(node lengthsmodel.Let) lean.Result[uint64, build.Diagnostics] {
	if strings.HasPrefix(node.Name, "_") {
		return lean.Err[uint64](lean.Cons(build.NewDiagnostic("lengths", "lengths.name", "reserved name", node.Span), build.Diagnostics{}))
	}
	return lean.Ok[uint64, build.Diagnostics](uint64(len(node.Name)))
}
