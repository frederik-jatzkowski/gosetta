//golean:verify:import examples.stack_machine_compiler.internal.typed.Termination
package lowered

import "github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"

func pushU8(value int64) ir.Op {
	// The type pass checks the range. Accumulate the eight bits with
	// arithmetic that go-lean can translate.
	bit7 := addBit(literal{Remaining: value, Byte: 0}, 128, 128)
	bit6 := addBit(bit7, 64, 64)
	bit5 := addBit(bit6, 32, 32)
	bit4 := addBit(bit5, 16, 16)
	bit3 := addBit(bit4, 8, 8)
	bit2 := addBit(bit3, 4, 4)
	bit1 := addBit(bit2, 2, 2)
	bit0 := addBit(bit1, 1, 1)
	return ir.MakePushU8(bit0.Byte)
}

type literal struct {
	Remaining int64
	Byte      uint8
}

func addBit(value literal, wide int64, bit uint8) literal {
	if value.Remaining < wide {
		return value
	}
	return literal{Remaining: value.Remaining - wide, Byte: value.Byte + bit}
}

func pushTrue() ir.Op {
	return ir.MakePushBool(true)
}

func pushFalse() ir.Op {
	return ir.MakePushBool(false)
}
