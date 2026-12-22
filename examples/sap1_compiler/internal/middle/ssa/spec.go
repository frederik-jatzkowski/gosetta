//go:build gosetta

package ssa

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program, block, instruction := f.Sort("Program"), f.Sort("Block"), f.Sort("Instruction")
	edge, end, parameter := f.Sort("Edge"), f.Sort("End"), f.Sort("Parameter")
	return f.Spec(program,
		f.Record(program, f.ListField("Blocks", block)),
		f.Record(block, f.Field[uint64]("ID"), f.ListField("Parameters", parameter), f.ListField("Code", instruction), f.SortField("End", end)),
		f.Record(parameter, f.Field[Register]("Register")),
		f.Record(edge, f.Field[uint64]("Target"), f.ListField("Arguments", parameter)),
		f.Enum(end,
			f.Variant("Halt"),
			f.Variant("Jump", f.SortField("Edge", edge)),
			f.Variant("Branch", f.Field[Register]("Condition"), f.SortField("Yes", edge), f.SortField("No", edge)),
			f.Variant("CompareBranch", f.Field[Operator]("Operator"), f.Field[Register]("Left"), f.Field[Register]("Right"), f.SortField("Yes", edge), f.SortField("No", edge)),
		),
		f.Enum(instruction,
			f.Variant("Literal", f.Field[Register]("Result"), f.Field[int64]("Value")),
			f.Variant("StaticLiteral", f.Field[Register]("Result"), f.Field[int64]("Value")),
			f.Variant("Copy", f.Field[Register]("Result"), f.Field[Register]("Source")),
			f.Variant("Binary", f.Field[Register]("Result"), f.Field[Operator]("Operator"), f.Field[Register]("Left"), f.Field[Register]("Right")),
			f.Variant("Not", f.Field[Register]("Result"), f.Field[Register]("Operand")),
			f.Variant("Output", f.Field[Register]("Value")),
		),
	)
}
