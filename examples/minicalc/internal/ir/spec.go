//go:build gosetta

package ir

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

// Spec defines the stack IR consumed by the MiniCalc VM.
func Spec() *gosetta.IRSpec {
	program := gosetta.IRSort("Program")
	op := gosetta.IRSort("Op")
	return gosetta.NewIRSpec().Root(program).
		Record(program).
		ListField("Ops", op).
		EndRecord().
		Enum(op).
		Variant("Push").Field[int64]("Value").EndVariant().
		Variant("Load").Field[uint32]("Slot").EndVariant().
		Variant("Store").Field[uint32]("Slot").EndVariant().
		Variant("Add").EndVariant().
		Variant("Mul").EndVariant().
		Variant("Halt").EndVariant().
		EndEnum()
}
