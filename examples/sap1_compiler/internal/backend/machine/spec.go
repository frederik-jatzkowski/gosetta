//go:build gosetta

package machine

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program, fragment, block := f.Sort("Program"), f.Sort("Fragment"), f.Sort("Block")
	instruction, end, data := f.Sort("Instruction"), f.Sort("End"), f.Sort("Data")
	return f.Spec(program,
		f.Record(program, f.ListField("Fragments", fragment)),
		f.Record(fragment, f.ListField("Blocks", block), f.ListField("Data", data)),
		f.Record(block, f.Field[Label]("Label"), f.ListField("Code", instruction), f.SortField("End", end)),
		f.Record(data, f.Field[Slot]("Slot"), f.Field[int64]("Value")),
		f.Enum(instruction,
			f.Variant("Immediate", f.Field[int64]("Value")),
			f.Variant("Memory", f.Field[MemoryOp]("Op"), f.Field[Slot]("Slot")),
			f.Variant("Output"),
		),
		f.Enum(end,
			f.Variant("Halt"),
			f.Variant("Jump", f.Field[Label]("Target")),
			f.Variant("Fallthrough", f.Field[Label]("Target")),
			f.Variant("Branch", f.Field[Flag]("Flag"), f.Field[Label]("Set"), f.Field[Label]("Clear")),
		),
	)
}
