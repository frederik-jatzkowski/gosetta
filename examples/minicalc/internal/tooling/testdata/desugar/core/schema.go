//go:build gosetta

package core

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Schema describes the handwritten nodes of this package, as if generated.
func Schema() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	sort := f.Sort("Expr")
	return f.Spec(sort, f.Enum(sort,
		f.Variant("Empty"),
		f.Variant("Value", f.Field[int64]("Value")),
		f.Variant("Not", f.SortField("Value", sort)),
		f.Variant("If", f.SortField("Condition", sort), f.SortField("Body", sort), f.SortField("Otherwise", sort)),
		f.Variant("Block", f.ListField("Items", sort)),
	))
}
