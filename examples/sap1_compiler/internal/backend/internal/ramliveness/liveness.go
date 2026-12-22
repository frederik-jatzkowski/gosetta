package ramliveness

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

//golean:export
func LiveOut(block BlockFlow, liveIn liveTable, slots uint) liveSet {
	return lean.FoldList(block.Successors, successorLive{LiveIn: liveIn, Count: slots, Live: liveSet{}}, mergeSuccessor).Live
}

//golean:export
func TransferAccess(item Access, live liveSet) liveSet {
	if item.Write {
		return live.Erase(item.Slot)
	}
	return live.Insert(item.Slot)
}

//golean:export
func FlowAt(blocks lean.Array[BlockFlow], index uint) BlockFlow {
	return blocks.Get(index).UnwrapOr(BlockFlow{Reverse: lean.List[Access]{}, Successors: lean.List[uint]{}})
}

type Liveness struct {
	Blocks  lean.Array[BlockFlow]
	Slots   uint
	LiveIn  liveTable
	Changed bool
}

func visitBlock(index uint, state Liveness) Liveness {
	block := FlowAt(state.Blocks, index)
	before := lean.FoldList(block.Reverse, LiveOut(block, state.LiveIn, state.Slots), TransferAccess)
	previous := state.LiveIn.Find(index).UnwrapOr(liveSet{})
	merged := lean.FoldN(state.Slots, union{Source: before, Result: previous, Changed: false}, mergeSlot)
	return Liveness{Blocks: state.Blocks, Slots: state.Slots, LiveIn: state.LiveIn.Insert(index, merged.Result),
		Changed: state.Changed || merged.Changed}
}

func sweep(_ uint, state Liveness) lean.FoldControl[Liveness] {
	result := lean.FoldN(state.Blocks.Size(), Liveness{
		Blocks: state.Blocks, Slots: state.Slots, LiveIn: state.LiveIn, Changed: false,
	}, visitBlock)
	return lean.FoldControl[Liveness]{State: result, Stop: !result.Changed}
}

func sweepsForSlot(_ uint, state Liveness) lean.FoldControl[Liveness] {
	return lean.FoldNUntil(state.Blocks.Size(), state, sweep)
}

//golean:export
func Solve(index FlowIndex) Liveness {
	initial := Liveness{Blocks: index.Blocks, Slots: index.Layout.Data.Size(), LiveIn: liveTable{}, Changed: false}
	// Each changing sweep adds at least one (block, slot) fact. Nested folds
	// bound the sweeps without multiplying the two counts.
	result := lean.FoldNUntil(initial.Slots, initial, sweepsForSlot)
	if result.Stop {
		return result.State
	}
	return sweep(0, result.State).State
}

//golean:export
func Union(source, result liveSet, slots uint) liveSet {
	return lean.FoldN(slots, union{Source: source, Result: result, Changed: false}, mergeSlot).Result
}
