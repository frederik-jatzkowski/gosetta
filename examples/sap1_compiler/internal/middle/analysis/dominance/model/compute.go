package dominancemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/graph/model"
)

type Fact struct {
	Reachable  bool
	Dominators lean.OrderedMap[uint, bool]
}

type Entry struct {
	Key  uint64
	Fact Fact
}

type Reachability struct {
	Graph   graphmodel.Graph
	Skip    uint
	Reached lean.OrderedMap[uint, bool]
}

func discover(state Reachability, index uint) Reachability {
	if index == state.Skip || state.Reached.Find(index).UnwrapOr(false) {
		return state
	}
	return Reachability{Graph: state.Graph, Skip: state.Skip, Reached: state.Reached.Insert(index, true)}
}

func walkSuccessor(i uint, state Successors) Successors {
	target := state.Edges.Get(i).UnwrapOr(graphmodel.BlockIndex(state.State.Skip))
	return Successors{Edges: state.Edges, State: discover(state.State, uint(target))}
}

type Successors struct {
	Edges lean.Array[graphmodel.BlockIndex]
	State Reachability
}

func walkBlock(index uint, state Reachability) Reachability {
	if !state.Reached.Find(index).UnwrapOr(false) {
		return state
	}
	edges := state.Graph.SuccessorFrom(graphmodel.BlockIndex(index)).UnwrapOr(lean.Array[graphmodel.BlockIndex]{})
	return lean.FoldN(edges.Size(), Successors{Edges: edges, State: state}, walkSuccessor).State
}

func scan(_ uint, state Reachability) Reachability {
	return lean.FoldN(state.Graph.Blocks().Size(), state, walkBlock)
}

func reachable(graph graphmodel.Graph, skip uint) lean.OrderedMap[uint, bool] {
	state := Reachability{Graph: graph, Skip: skip, Reached: lean.OrderedMap[uint, bool]{}}
	entry := graph.Entry().Get(0).UnwrapOr(graphmodel.BlockIndex(skip))
	return lean.FoldN(graph.Blocks().Size(), discover(state, uint(entry)), scan).Reached
}

type EntryBuild struct {
	Graph   graphmodel.Graph
	Reached lean.OrderedMap[uint, bool]
	Without lean.Array[lean.OrderedMap[uint, bool]]
	Entries lean.List[Entry]
	NextKey uint64
}

func omitBlock(index uint, state EntryBuild) EntryBuild {
	return EntryBuild{Graph: state.Graph, Reached: state.Reached, Without: state.Without.Push(reachable(state.Graph, index)), Entries: state.Entries, NextKey: state.NextKey}
}

type DominatorBuild struct {
	Input      EntryBuild
	Target     uint
	Dominators lean.OrderedMap[uint, bool]
}

func blockKey(graph graphmodel.Graph, index uint) uint {
	return graph.Blocks().Get(index).UnwrapOr(graphmodel.Block{ID: 0}).ID
}

func checkDominator(candidate uint, state DominatorBuild) DominatorBuild {
	without := state.Input.Without.Get(candidate).UnwrapOr(lean.OrderedMap[uint, bool]{})
	if without.Find(state.Target).UnwrapOr(false) {
		return state
	}
	id := blockKey(state.Input.Graph, candidate)
	return DominatorBuild{Input: state.Input, Target: state.Target, Dominators: state.Dominators.Insert(id, true)}
}

func computeEntry(index uint, state EntryBuild) EntryBuild {
	reached := state.Reached.Find(index).UnwrapOr(false)
	empty := lean.OrderedMap[uint, bool]{}
	fact := Fact{Reachable: reached, Dominators: dominators(index, state, reached, empty)}
	entry := Entry{Key: state.NextKey, Fact: fact}
	return EntryBuild{Graph: state.Graph, Reached: state.Reached, Without: state.Without, Entries: lean.Cons(entry, state.Entries), NextKey: state.NextKey + 1}
}

func dominators(index uint, state EntryBuild, reached bool, empty lean.OrderedMap[uint, bool]) lean.OrderedMap[uint, bool] {
	if !reached {
		return empty
	}
	return lean.FoldN(state.Graph.Blocks().Size(), DominatorBuild{Input: state, Target: index, Dominators: empty}, checkDominator).Dominators
}

// Compute tests whether deleting a vertex disconnects each reachable block
// from entry. At most one scan per vertex covers every simple path.
//
//golean:export
func Compute(graph graphmodel.Graph) lean.List[Entry] {
	count := graph.Blocks().Size()
	initial := EntryBuild{Graph: graph, Reached: reachable(graph, count),
		Without: lean.Array[lean.OrderedMap[uint, bool]]{}, Entries: lean.List[Entry]{}, NextKey: 0}
	return lean.FoldN(count, lean.FoldN(count, initial, omitBlock), computeEntry).Entries
}
