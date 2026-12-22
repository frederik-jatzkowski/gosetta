package foldmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

type lookup struct {
	Register ssa.Register
	Value    lean.Option[int64]
}

func findLiteral(literal ssa.Literal, state lookup) lean.FoldControl[lookup] {
	if literal.Result.Equals(state.Register) {
		return lean.FoldControl[lookup]{State: lookup{Register: state.Register, Value: lean.Some(literal.Value)}, Stop: true}
	}
	return lean.FoldControl[lookup]{State: state, Stop: false}
}

func literalValue(literals lean.List[ssa.Literal], register ssa.Register) int64 {
	initial := lookup{Register: register, Value: lean.None[int64]()}
	return lean.FoldListUntil(literals, initial, findLiteral).State.Value.UnwrapOr(-1)
}

func boolValue(value bool) int64 {
	if value {
		return 1
	}
	return 0
}

func foldBinary(op ssa.Operator, left, right int64) int64 {
	if left < 0 || left > 255 || right < 0 || right > 255 {
		return -1
	}
	if op == ssa.Add {
		sum := left + right
		if sum > 255 {
			return sum - 256
		}
		return sum
	}
	if op == ssa.Sub {
		difference := left - right
		if difference < 0 {
			return difference + 256
		}
		return difference
	}
	if op == ssa.Equal {
		return boolValue(left == right)
	}
	if op == ssa.NotEqual {
		return boolValue(left != right)
	}
	if op == ssa.Less {
		return boolValue(left < right)
	}
	return -1
}

type scan struct {
	Literals lean.List[ssa.Literal]
	Reversed lean.List[ssa.Instruction]
	Changed  bool
}

func appendFolded(register ssa.Register, value int64, state scan) scan {
	literal := ssa.Literal{Result: register, Value: value}
	return scan{Literals: lean.Cons(literal, state.Literals),
		Reversed: lean.Cons(ssa.MakeLiteral(register, value), state.Reversed), Changed: true}
}

func foldInstruction(inst ssa.Instruction, state scan) scan {
	switch node := inst.Case().(type) {
	case ssa.Literal:
		return scan{Literals: lean.Cons(node, state.Literals), Reversed: lean.Cons(inst, state.Reversed), Changed: state.Changed}
	case ssa.Binary:
		left := literalValue(state.Literals, node.Left)
		right := literalValue(state.Literals, node.Right)
		value := foldBinary(node.Operator, left, right)
		if value >= 0 {
			return appendFolded(node.Result, value, state)
		}
	case ssa.Not:
		value := literalValue(state.Literals, node.Operand)
		if value == 0 || value == 1 {
			return appendFolded(node.Result, 1-value, state)
		}
	case ssa.StaticLiteral:
	case ssa.Copy:
	case ssa.Output:
	}
	return scan{Literals: state.Literals, Reversed: lean.Cons(inst, state.Reversed), Changed: state.Changed}
}

func prependInstruction(inst ssa.Instruction, code lean.List[ssa.Instruction]) lean.List[ssa.Instruction] {
	return lean.Cons(inst, code)
}

//golean:export
func FoldBlock(block ssa.Block) lean.Option[ssa.Block] {
	empty := lean.List[ssa.Instruction]{}
	result := lean.FoldList(block.Code, scan{Literals: lean.List[ssa.Literal]{}, Reversed: empty, Changed: false}, foldInstruction)
	if !result.Changed {
		return lean.None[ssa.Block]()
	}
	code := lean.FoldList(result.Reversed, empty, prependInstruction)
	return lean.Some(ssa.MakeBlock(block.ID, block.Parameters, code, block.End))
}
