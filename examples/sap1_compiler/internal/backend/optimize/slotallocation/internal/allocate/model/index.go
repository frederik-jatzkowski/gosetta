package allocatemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

type layout struct {
	Data   lean.Array[machine.Data]
	Blocks lean.Array[machine.Block]
}

func pushData(data machine.Data, items lean.Array[machine.Data]) lean.Array[machine.Data] {
	return items.Push(data)
}

func pushBlock(block machine.Block, blocks lean.Array[machine.Block]) lean.Array[machine.Block] {
	return blocks.Push(block)
}

func collectLayout(fragment machine.Fragment, state layout) layout {
	return layout{Data: lean.FoldList(fragment.Data, state.Data, pushData),
		Blocks: lean.FoldList(fragment.Blocks, state.Blocks, pushBlock)}
}

type slotLookup struct {
	Data  lean.Array[machine.Data]
	Slot  machine.Slot
	Index uint
}

func findSlot(index uint, state slotLookup) lean.FoldControl[slotLookup] {
	item := state.Data.Get(index).UnwrapOr(machine.MakeData(machine.MakeZeroSlot(), 0))
	if item.Slot.Equals(state.Slot) {
		return lean.FoldControl[slotLookup]{State: slotLookup{Data: state.Data, Slot: state.Slot, Index: index}, Stop: true}
	}
	return lean.FoldControl[slotLookup]{State: state, Stop: false}
}

func slotIndex(data lean.Array[machine.Data], slot machine.Slot) uint {
	return lean.FoldNUntil(data.Size(), slotLookup{Data: data, Slot: slot, Index: data.Size()}, findSlot).State.Index
}

type labelLookup struct {
	Blocks lean.Array[machine.Block]
	Label  machine.Label
	Index  uint
}

func blockAt(blocks lean.Array[machine.Block], index uint) machine.Block {
	return blocks.Get(index).UnwrapOr(machine.MakeBlock(machine.Label{Block: 0, Sequence: 0, Role: 0},
		lean.List[machine.Instruction]{}, machine.MakeHalt()))
}

func findLabel(index uint, state labelLookup) lean.FoldControl[labelLookup] {
	if blockAt(state.Blocks, index).Label.Equals(state.Label) {
		return lean.FoldControl[labelLookup]{State: labelLookup{Blocks: state.Blocks, Label: state.Label, Index: index}, Stop: true}
	}
	return lean.FoldControl[labelLookup]{State: state, Stop: false}
}

func labelIndex(blocks lean.Array[machine.Block], label machine.Label) uint {
	return lean.FoldNUntil(blocks.Size(), labelLookup{Blocks: blocks, Label: label, Index: blocks.Size()}, findLabel).State.Index
}

type access struct {
	Slot  uint
	Write bool
}

type blockFlow struct {
	Reverse    lean.List[access]
	Successors lean.List[uint]
}

type blockScan struct {
	Data    lean.Array[machine.Data]
	Reverse lean.List[access]
	Valid   bool
}

func collectAccess(inst machine.Instruction, state blockScan) blockScan {
	switch node := inst.Case().(type) {
	case machine.Memory:
		slot := slotIndex(state.Data, node.Slot)
		validOp := node.Op == machine.Load || node.Op == machine.Store || node.Op == machine.Add || node.Op == machine.Sub
		return blockScan{Data: state.Data, Reverse: lean.Cons(access{Slot: slot, Write: node.Op == machine.Store}, state.Reverse),
			Valid: state.Valid && slot < state.Data.Size() && validOp}
	case machine.Immediate:
	case machine.Output:
	}
	return state
}

type successors struct {
	Indices lean.List[uint]
	Valid   bool
}

func collectSuccessors(end machine.End, blocks lean.Array[machine.Block]) successors {
	empty := lean.List[uint]{}
	switch node := end.Case().(type) {
	case machine.Jump:
		index := labelIndex(blocks, node.Target)
		return successors{Indices: lean.Cons(index, empty), Valid: index < blocks.Size()}
	case machine.Branch:
		set := labelIndex(blocks, node.Set)
		clear := labelIndex(blocks, node.Clear)
		return successors{Indices: lean.Cons(set, lean.Cons(clear, empty)), Valid: set < blocks.Size() && clear < blocks.Size()}
	case machine.Halt:
	}
	return successors{Indices: empty, Valid: true}
}

type flowIndex struct {
	Layout layout
	Blocks lean.Array[blockFlow]
	Valid  bool
}

func indexBlock(index uint, state flowIndex) flowIndex {
	block := blockAt(state.Layout.Blocks, index)
	code := lean.FoldList(block.Code, blockScan{Data: state.Layout.Data, Reverse: lean.List[access]{}, Valid: true}, collectAccess)
	edges := collectSuccessors(block.End, state.Layout.Blocks)
	return flowIndex{
		Layout: state.Layout, Blocks: state.Blocks.Push(blockFlow{Reverse: code.Reverse, Successors: edges.Indices}),
		Valid: state.Valid && code.Valid && edges.Valid && labelIndex(state.Layout.Blocks, block.Label) == index,
	}
}

type dataCheck struct {
	Data  lean.Array[machine.Data]
	Valid bool
}

func checkSlot(index uint, state dataCheck) lean.FoldControl[dataCheck] {
	item := state.Data.Get(index).UnwrapOr(machine.MakeData(machine.MakeZeroSlot(), 0))
	valid := slotIndex(state.Data, item.Slot) == index
	return lean.FoldControl[dataCheck]{State: dataCheck{Data: state.Data, Valid: valid}, Stop: !valid}
}

func indexProgram(program machine.Program) flowIndex {
	items := lean.FoldList(program.Fragments,
		layout{Data: lean.Array[machine.Data]{}, Blocks: lean.Array[machine.Block]{}}, collectLayout)
	valid := lean.FoldNUntil(items.Data.Size(), dataCheck{Data: items.Data, Valid: true}, checkSlot).State.Valid
	return lean.FoldN(items.Blocks.Size(), flowIndex{Layout: items, Blocks: lean.Array[blockFlow]{}, Valid: valid}, indexBlock)
}
