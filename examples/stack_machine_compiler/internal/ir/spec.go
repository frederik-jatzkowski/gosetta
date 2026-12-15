//go:build gosetta

package ir

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
	program := gosetta.IRSort("Program")
	op := gosetta.IRSort("Op")
	return gosetta.NewIRSpec().Root(program).
		Record(program).ListField("Ops", op).EndRecord().
		Enum(op).
		Variant("PushU8").Field[uint8]("Value").EndVariant().
		Variant("PushBool").Field[bool]("Value").EndVariant().
		Variant("Add").EndVariant().
		Variant("Sub").EndVariant().
		Variant("Eq").EndVariant().
		Variant("Lt").EndVariant().
		Variant("And").EndVariant().
		Variant("Not").EndVariant().
		Variant("Halt").EndVariant().
		EndEnum()
}
