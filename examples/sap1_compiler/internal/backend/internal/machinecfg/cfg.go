package machinecfg

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

type labelLookup struct {
	Blocks lean.Array[machine.Block]
	Label  machine.Label
	Index  uint
}

//golean:export
func BlockAt(blocks lean.Array[machine.Block], index uint) machine.Block {
	return blocks.Get(index).UnwrapOr(machine.MakeBlock(machine.Label{Block: 0, Sequence: 0, Role: 0},
		lean.List[machine.Instruction]{}, machine.MakeHalt()))
}

func findLabel(index uint, state labelLookup) lean.FoldControl[labelLookup] {
	if BlockAt(state.Blocks, index).Label.Equals(state.Label) {
		return lean.FoldControl[labelLookup]{State: labelLookup{Blocks: state.Blocks, Label: state.Label, Index: index}, Stop: true}
	}
	return lean.FoldControl[labelLookup]{State: state, Stop: false}
}

//golean:export
func LabelIndex(blocks lean.Array[machine.Block], label machine.Label) uint {
	return lean.FoldNUntil(blocks.Size(), labelLookup{Blocks: blocks, Label: label, Index: blocks.Size()}, findLabel).State.Index
}

type Successors struct {
	Indices lean.List[uint]
	Valid   bool
}

//golean:export
func CollectSuccessors(end machine.End, blocks lean.Array[machine.Block]) Successors {
	empty := lean.List[uint]{}
	switch node := end.Case().(type) {
	case machine.Jump:
		index := LabelIndex(blocks, node.Target)
		return Successors{Indices: lean.Cons(index, empty), Valid: index < blocks.Size()}
	case machine.Fallthrough:
		index := LabelIndex(blocks, node.Target)
		return Successors{Indices: lean.Cons(index, empty), Valid: index < blocks.Size()}
	case machine.Branch:
		set := LabelIndex(blocks, node.Set)
		clear := LabelIndex(blocks, node.Clear)
		return Successors{Indices: lean.Cons(set, lean.Cons(clear, empty)), Valid: set < blocks.Size() && clear < blocks.Size()}
	case machine.Halt:
	}
	return Successors{Indices: empty, Valid: true}
}
