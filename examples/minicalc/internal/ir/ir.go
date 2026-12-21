//go:build gosetta

package ir

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec defines the stack IR consumed by the MiniCalc VM.
func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program := f.Sort("Program")
	op := f.Sort("Op")
	return f.Spec(program,
		f.Record(program, f.ListField("Ops", op)),
		f.Enum(op,
			f.Variant("Push", f.Field[int64]("Value")),
			f.Variant("Load", f.Field[uint32]("Slot")),
			f.Variant("Store", f.Field[uint32]("Slot")),
			f.Variant("Add"),
			f.Variant("Mul"),
			f.Variant("Halt"),
		),
	)
}
