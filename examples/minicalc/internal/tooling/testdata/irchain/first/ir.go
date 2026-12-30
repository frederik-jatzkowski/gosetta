//go:build gosetta

package first

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program, entry := f.Sort("Program"), f.Sort("Entry")
	return f.Spec(program,
		f.Record(program, f.ListField("Entries", entry)),
		f.Enum(entry,
			f.Variant("Declare", f.Field[string]("Name")),
			f.Variant("Reference", f.Field[string]("Name"), f.Span()),
		),
	)
}
