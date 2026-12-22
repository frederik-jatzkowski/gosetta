package allocatemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/internal/ramliveness"
)

type liveSet = lean.OrderedSet[uint]
type liveTable = lean.OrderedMap[uint, liveSet]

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
	merged := ramliveness.Union(state.Live, edges, state.Slots)
	graph := interference{Edges: state.Graph.Edges.Insert(slot, merged), Used: state.Graph.Used}
	return interferenceScan{Slots: state.Slots, Live: state.Live, Graph: graph}
}

func connectExit(slot uint, state interferenceScan) interferenceScan {
	if state.Live.Contains(slot) {
		return connect(slot, state)
	}
	return state
}

func connectAccess(item ramliveness.Access, state interferenceScan) interferenceScan {
	// A store clobbers its assigned byte even when the stored value is dead.
	conflicts := connect(item.Slot, state)
	graph := interference{Edges: conflicts.Graph.Edges, Used: conflicts.Graph.Used.Insert(item.Slot)}
	return interferenceScan{Slots: state.Slots, Live: ramliveness.TransferAccess(item, state.Live), Graph: graph}
}

type interferenceBuild struct {
	Liveness ramliveness.Liveness
	Graph    interference
}

func scanInterference(index uint, state interferenceBuild) interferenceBuild {
	block := ramliveness.FlowAt(state.Liveness.Blocks, index)
	out := ramliveness.LiveOut(block, state.Liveness.LiveIn, state.Liveness.Slots)
	initial := interferenceScan{Slots: state.Liveness.Slots, Live: out, Graph: state.Graph}
	exit := lean.FoldN(state.Liveness.Slots, initial, connectExit)
	result := lean.FoldList(block.Reverse, exit, connectAccess)
	return interferenceBuild{Liveness: state.Liveness, Graph: result.Graph}
}

func buildInterference(state ramliveness.Liveness) interference {
	empty := interference{Edges: liveTable{}, Used: liveSet{}}
	return lean.FoldN(state.Blocks.Size(), interferenceBuild{Liveness: state, Graph: empty}, scanInterference).Graph
}
