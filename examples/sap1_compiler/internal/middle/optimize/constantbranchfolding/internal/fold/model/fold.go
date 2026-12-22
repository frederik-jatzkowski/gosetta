package foldmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

type literalLookup struct {
	Condition ssa.Register
	Value     lean.Option[int64]
}

func findLiteral(instruction ssa.Instruction, state literalLookup) lean.FoldControl[literalLookup] {
	switch node := instruction.Case().(type) {
	case ssa.StaticLiteral:
	case ssa.Literal:
		if node.Result.Equals(state.Condition) {
			return lean.FoldControl[literalLookup]{
				State: literalLookup{Condition: state.Condition, Value: lean.Some(node.Value)},
				Stop:  true,
			}
		}
	case ssa.Copy:
	case ssa.Binary:
	case ssa.Not:
	case ssa.Output:
	}
	return lean.FoldControl[literalLookup]{State: state, Stop: false}
}

//golean:export
func FoldBlock(block ssa.Block) lean.Option[ssa.Block] {
	switch node := block.End.Case().(type) {
	case ssa.Branch:
		initial := literalLookup{Condition: node.Condition, Value: lean.None[int64]()}
		result := lean.FoldListUntil(block.Code, initial, findLiteral)
		value := result.State.Value.UnwrapOr(-1)
		if value == 0 {
			return lean.Some(ssa.MakeBlock(block.ID, block.Parameters, block.Code, ssa.MakeJump(node.No)))
		}
		if value == 1 {
			return lean.Some(ssa.MakeBlock(block.ID, block.Parameters, block.Code, ssa.MakeJump(node.Yes)))
		}
	case ssa.Halt:
	case ssa.Jump:
	case ssa.CompareBranch:
	}
	return lean.None[ssa.Block]()
}
