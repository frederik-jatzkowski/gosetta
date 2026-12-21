//go:build gosetta

package second

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.NewIRFactory(build.Types())
	program, entry := f.Sort("Program"), f.Sort("Entry")
	return f.Spec(program,
		f.Record(program, f.ListField("Entries", entry)),
		f.Record(entry, f.Field[string]("Name"), f.Field[uint32]("Slot")),
	)
}
