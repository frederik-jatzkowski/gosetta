package eliminatemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

type scan struct {
	Slot     lean.Option[machine.Slot]
	Reversed lean.List[machine.Instruction]
	Changed  bool
}

func scanInstruction(inst machine.Instruction, state scan) scan {
	reversed := lean.Cons(inst, state.Reversed)
	switch node := inst.Case().(type) {
	case machine.Memory:
		if node.Op == machine.Load || node.Op == machine.Store {
			if state.Slot.IsSome() && state.Slot.UnwrapOr(machine.MakeZeroSlot()).Equals(node.Slot) {
				return scan{Slot: state.Slot, Reversed: state.Reversed, Changed: true}
			}
			return scan{Slot: lean.Some(node.Slot), Reversed: reversed, Changed: state.Changed}
		}
	case machine.Output:
		return scan{Slot: state.Slot, Reversed: reversed, Changed: state.Changed}
	case machine.Immediate:
	}
	return scan{Slot: lean.None[machine.Slot](), Reversed: reversed, Changed: state.Changed}
}

func prependInstruction(inst machine.Instruction, code lean.List[machine.Instruction]) lean.List[machine.Instruction] {
	return lean.Cons(inst, code)
}

//golean:export
func RewriteBlock(block machine.Block) lean.Option[machine.Block] {
	empty := lean.List[machine.Instruction]{}
	result := lean.FoldList(block.Code, scan{Slot: lean.None[machine.Slot](), Reversed: empty, Changed: false}, scanInstruction)
	if !result.Changed {
		return lean.None[machine.Block]()
	}
	code := lean.FoldList(result.Reversed, empty, prependInstruction)
	return lean.Some(machine.MakeBlock(block.Label, code, block.End))
}
