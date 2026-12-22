package allocatemodel

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

type liveSet = lean.OrderedSet[uint]
type liveTable = lean.OrderedMap[uint, liveSet]

type union struct {
	Source  liveSet
	Result  liveSet
	Changed bool
}

func mergeSlot(slot uint, state union) union {
	if state.Source.Contains(slot) && !state.Result.Contains(slot) {
		return union{Source: state.Source, Result: state.Result.Insert(slot), Changed: true}
	}
	return state
}

type successorLive struct {
	LiveIn liveTable
	Count  uint
	Live   liveSet
}

func mergeSuccessor(index uint, state successorLive) successorLive {
	next := state.LiveIn.Find(index).UnwrapOr(liveSet{})
	merged := lean.FoldN(state.Count, union{Source: next, Result: state.Live, Changed: false}, mergeSlot)
	return successorLive{LiveIn: state.LiveIn, Count: state.Count, Live: merged.Result}
}

func liveOut(block blockFlow, liveIn liveTable, slots uint) liveSet {
	return lean.FoldList(block.Successors, successorLive{LiveIn: liveIn, Count: slots, Live: liveSet{}}, mergeSuccessor).Live
}

func transferAccess(item access, live liveSet) liveSet {
	if item.Write {
		return live.Erase(item.Slot)
	}
	return live.Insert(item.Slot)
}

func flowAt(blocks lean.Array[blockFlow], index uint) blockFlow {
	return blocks.Get(index).UnwrapOr(blockFlow{Reverse: lean.List[access]{}, Successors: lean.List[uint]{}})
}

type liveness struct {
	Blocks  lean.Array[blockFlow]
	Slots   uint
	LiveIn  liveTable
	Changed bool
}

func visitBlock(index uint, state liveness) liveness {
	block := flowAt(state.Blocks, index)
	before := lean.FoldList(block.Reverse, liveOut(block, state.LiveIn, state.Slots), transferAccess)
	previous := state.LiveIn.Find(index).UnwrapOr(liveSet{})
	merged := lean.FoldN(state.Slots, union{Source: before, Result: previous, Changed: false}, mergeSlot)
	return liveness{Blocks: state.Blocks, Slots: state.Slots, LiveIn: state.LiveIn.Insert(index, merged.Result),
		Changed: state.Changed || merged.Changed}
}

func sweep(_ uint, state liveness) lean.FoldControl[liveness] {
	result := lean.FoldN(state.Blocks.Size(), liveness{
		Blocks: state.Blocks, Slots: state.Slots, LiveIn: state.LiveIn, Changed: false,
	}, visitBlock)
	return lean.FoldControl[liveness]{State: result, Stop: !result.Changed}
}

func sweepsForSlot(_ uint, state liveness) lean.FoldControl[liveness] {
	return lean.FoldNUntil(state.Blocks.Size(), state, sweep)
}

func solveLiveness(index flowIndex) liveness {
	initial := liveness{Blocks: index.Blocks, Slots: index.Layout.Data.Size(), LiveIn: liveTable{}, Changed: false}
	// Each changing sweep adds at least one (block, slot) fact. Nested folds
	// bound the sweeps without multiplying the two counts.
	result := lean.FoldNUntil(initial.Slots, initial, sweepsForSlot)
	if result.Stop {
		return result.State
	}
	return sweep(0, result.State).State
}

type interference struct {
	Edges liveTable
	Used  liveSet
}

type interferenceScan struct {
	Slots uint
	Live  liveSet
	Graph interference
}

func connect(slot uint, state interferenceScan) interferenceScan {
	edges := state.Graph.Edges.Find(slot).UnwrapOr(liveSet{})
	merged := lean.FoldN(state.Slots, union{Source: state.Live, Result: edges, Changed: false}, mergeSlot)
	graph := interference{Edges: state.Graph.Edges.Insert(slot, merged.Result), Used: state.Graph.Used}
	return interferenceScan{Slots: state.Slots, Live: state.Live, Graph: graph}
}

func connectExit(slot uint, state interferenceScan) interferenceScan {
	if state.Live.Contains(slot) {
		return connect(slot, state)
	}
	return state
}

func connectAccess(item access, state interferenceScan) interferenceScan {
	// A store clobbers its assigned byte even when the stored value is dead.
	conflicts := connect(item.Slot, state)
	graph := interference{Edges: conflicts.Graph.Edges, Used: conflicts.Graph.Used.Insert(item.Slot)}
	return interferenceScan{Slots: state.Slots, Live: transferAccess(item, state.Live), Graph: graph}
}

type interferenceBuild struct {
	Liveness liveness
	Graph    interference
}

func scanInterference(index uint, state interferenceBuild) interferenceBuild {
	block := flowAt(state.Liveness.Blocks, index)
	out := liveOut(block, state.Liveness.LiveIn, state.Liveness.Slots)
	initial := interferenceScan{Slots: state.Liveness.Slots, Live: out, Graph: state.Graph}
	exit := lean.FoldN(state.Liveness.Slots, initial, connectExit)
	result := lean.FoldList(block.Reverse, exit, connectAccess)
	return interferenceBuild{Liveness: state.Liveness, Graph: result.Graph}
}

func buildInterference(state liveness) interference {
	empty := interference{Edges: liveTable{}, Used: liveSet{}}
	return lean.FoldN(state.Blocks.Size(), interferenceBuild{Liveness: state, Graph: empty}, scanInterference).Graph
}
