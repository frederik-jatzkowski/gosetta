//go:build gosetta

package ir

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program := f.Sort("Program")
	op := f.Sort("Op")
	return f.Spec(program,
		f.Record(program, f.ListField("Ops", op)),
		f.Enum(op,
			f.Variant("PushU8", f.Field[uint8]("Value")),
			f.Variant("PushBool", f.Field[bool]("Value")),
			f.Variant("Add"),
			f.Variant("Sub"),
			f.Variant("Eq"),
			f.Variant("Lt"),
			f.Variant("And"),
			f.Variant("Not"),
			f.Variant("Halt"),
		),
	)
}
