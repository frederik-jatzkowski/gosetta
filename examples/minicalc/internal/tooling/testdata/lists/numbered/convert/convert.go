// Package convert uses strconv, so its helpers are opaque to Lean.
package convert

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/model"
)

//golean:opaque
func Number(node numberedmodel.Number) lean.Result[uint64, build.Diagnostics] {
	digits, base := node.Text, 10
	if text, ok := strings.CutPrefix(node.Text, "0x"); ok {
		digits, base = text, 16
	} else if text, ok := strings.CutPrefix(node.Text, "0b"); ok {
		digits, base = text, 2
	}
	value, err := strconv.ParseUint(digits, base, 64)
	if err != nil {
		message := fmt.Sprintf("%s does not fit in 64 bits", node.Text)
		return lean.Err[uint64](lean.Cons(build.NewDiagnostic("numbered", "numbered.range", message, node.Span), build.Diagnostics{}))
	}
	return lean.Ok[uint64, build.Diagnostics](value)
}
