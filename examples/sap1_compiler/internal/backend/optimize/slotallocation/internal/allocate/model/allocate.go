package allocatemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/internal/ramliveness"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

type allocation struct {
	Data    lean.Array[machine.Data]
	Graph   interference
	Owners  lean.Array[uint]
	Changed bool
}

func canShare(item machine.Data) bool {
	return item.Slot.IsRegister() && item.Value == 0
}

type colorSearch struct {
	Allocation allocation
	Slot       uint
	Forbidden  liveSet
}

func forbidConflict(index uint, state colorSearch) colorSearch {
	edges := state.Allocation.Graph.Edges
	forward := edges.Find(state.Slot).UnwrapOr(liveSet{})
	backward := edges.Find(index).UnwrapOr(liveSet{})
	if forward.Contains(index) || backward.Contains(state.Slot) {
		owner := state.Allocation.Owners.Get(index).UnwrapOr(index)
		return colorSearch{Allocation: state.Allocation, Slot: state.Slot, Forbidden: state.Forbidden.Insert(owner)}
	}
	return state
}

type ownerChoice struct {
	Search colorSearch
	Owner  uint
}

func chooseOwner(index uint, state ownerChoice) lean.FoldControl[ownerChoice] {
	alloc := state.Search.Allocation
	item := alloc.Data.Get(index).UnwrapOr(machine.MakeData(machine.MakeZeroSlot(), 0))
	if alloc.Owners.Get(index).UnwrapOr(index) == index && alloc.Graph.Used.Contains(index) &&
		canShare(item) && !state.Search.Forbidden.Contains(index) {
		return lean.FoldControl[ownerChoice]{State: ownerChoice{Search: state.Search, Owner: index}, Stop: true}
	}
	return lean.FoldControl[ownerChoice]{State: state, Stop: false}
}

func assignSlot(index uint, state allocation) allocation {
	if !state.Graph.Used.Contains(index) {
		return allocation{Data: state.Data, Graph: state.Graph, Owners: state.Owners.Push(index), Changed: true}
	}
	item := state.Data.Get(index).UnwrapOr(machine.MakeData(machine.MakeZeroSlot(), 0))
	if !canShare(item) {
		return allocation{Data: state.Data, Graph: state.Graph, Owners: state.Owners.Push(index), Changed: state.Changed}
	}
	search := lean.FoldN(index, colorSearch{Allocation: state, Slot: index, Forbidden: liveSet{}}, forbidConflict)
	choice := lean.FoldNUntil(index, ownerChoice{Search: search, Owner: index}, chooseOwner).State
	return allocation{Data: state.Data, Graph: state.Graph, Owners: state.Owners.Push(choice.Owner),
		Changed: state.Changed || choice.Owner != index}
}

type instructions struct {
	Allocation allocation
	Reversed   lean.List[machine.Instruction]
}

func rewriteInstruction(inst machine.Instruction, state instructions) instructions {
	alloc := state.Allocation
	switch node := inst.Case().(type) {
	case machine.Memory:
		slot := ramliveness.SlotIndex(alloc.Data, node.Slot)
		owner := alloc.Owners.Get(slot).UnwrapOr(slot)
		item := alloc.Data.Get(owner).UnwrapOr(machine.MakeData(node.Slot, 0))
		result := machine.MakeMemory(node.Op, item.Slot)
		return instructions{Allocation: alloc, Reversed: lean.Cons(result, state.Reversed)}
	case machine.Immediate:
	case machine.Output:
	}
	return instructions{Allocation: alloc, Reversed: lean.Cons(inst, state.Reversed)}
}

func prependInstruction(inst machine.Instruction, code lean.List[machine.Instruction]) lean.List[machine.Instruction] {
	return lean.Cons(inst, code)
}

type blocks struct {
	Allocation allocation
	Reversed   lean.List[machine.Block]
}

func rewriteBlock(block machine.Block, state blocks) blocks {
	empty := lean.List[machine.Instruction]{}
	code := lean.FoldList(block.Code, instructions{Allocation: state.Allocation, Reversed: empty}, rewriteInstruction)
	result := machine.MakeBlock(block.Label, lean.FoldList(code.Reversed, empty, prependInstruction), block.End)
	return blocks{Allocation: state.Allocation, Reversed: lean.Cons(result, state.Reversed)}
}

func prependBlock(block machine.Block, tail lean.List[machine.Block]) lean.List[machine.Block] {
	return lean.Cons(block, tail)
}

type declarations struct {
	Allocation allocation
	Reversed   lean.List[machine.Data]
}

func keepData(item machine.Data, state declarations) declarations {
	index := ramliveness.SlotIndex(state.Allocation.Data, item.Slot)
	if state.Allocation.Graph.Used.Contains(index) && state.Allocation.Owners.Get(index).UnwrapOr(index) == index {
		return declarations{Allocation: state.Allocation, Reversed: lean.Cons(item, state.Reversed)}
	}
	return state
}

func prependData(item machine.Data, tail lean.List[machine.Data]) lean.List[machine.Data] {
	return lean.Cons(item, tail)
}

type fragments struct {
	Allocation allocation
	Reversed   lean.List[machine.Fragment]
}

func rewriteFragment(fragment machine.Fragment, state fragments) fragments {
	noBlocks := lean.List[machine.Block]{}
	noData := lean.List[machine.Data]{}
	updated := lean.FoldList(fragment.Blocks, blocks{Allocation: state.Allocation, Reversed: noBlocks}, rewriteBlock)
	kept := lean.FoldList(fragment.Data, declarations{Allocation: state.Allocation, Reversed: noData}, keepData)
	result := machine.MakeFragment(lean.FoldList(updated.Reversed, noBlocks, prependBlock),
		lean.FoldList(kept.Reversed, noData, prependData))
	return fragments{Allocation: state.Allocation, Reversed: lean.Cons(result, state.Reversed)}
}

func prependFragment(fragment machine.Fragment, tail lean.List[machine.Fragment]) lean.List[machine.Fragment] {
	return lean.Cons(fragment, tail)
}

//golean:export
func RewriteProgram(program machine.Program) lean.Option[machine.Program] {
	index := ramliveness.IndexProgram(program)
	if !index.Valid {
		return lean.None[machine.Program]()
	}
	live := ramliveness.Solve(index)
	if live.Changed {
		return lean.None[machine.Program]()
	}
	alloc := lean.FoldN(index.Layout.Data.Size(), allocation{
		Data: index.Layout.Data, Graph: buildInterference(live), Owners: lean.Array[uint]{}, Changed: false,
	}, assignSlot)
	if !alloc.Changed {
		return lean.None[machine.Program]()
	}
	empty := lean.List[machine.Fragment]{}
	result := lean.FoldList(program.Fragments, fragments{Allocation: alloc, Reversed: empty}, rewriteFragment)
	return lean.Some(machine.MakeProgram(lean.FoldList(result.Reversed, empty, prependFragment)))
}
