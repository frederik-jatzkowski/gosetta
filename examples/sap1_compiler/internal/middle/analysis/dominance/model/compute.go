package dominancemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/graph/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/reachability/model"
)

type Fact struct {
	Reachable  bool
	Dominators lean.OrderedMap[uint64, bool]
}

type Entry struct {
	Key  uint64
	Fact Fact
}

type EntryBuild struct {
	Graph   graphmodel.Graph
	Reached lean.OrderedMap[uint, bool]
	Without lean.Array[lean.OrderedMap[uint, bool]]
	Entries lean.List[Entry]
	NextKey uint64
}

func omitBlock(index uint, state EntryBuild) EntryBuild {
	return EntryBuild{Graph: state.Graph, Reached: state.Reached, Without: state.Without.Push(reachabilitymodel.Reachable(state.Graph, index)), Entries: state.Entries, NextKey: state.NextKey}
}

type DominatorBuild struct {
	Input      EntryBuild
	Target     uint
	Dominators lean.OrderedMap[uint64, bool]
}

func blockKey(graph graphmodel.Graph, index uint) uint64 {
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
	empty := lean.OrderedMap[uint64, bool]{}
	fact := Fact{Reachable: reached, Dominators: dominators(index, state, reached, empty)}
	entry := Entry{Key: state.NextKey, Fact: fact}
	return EntryBuild{Graph: state.Graph, Reached: state.Reached, Without: state.Without, Entries: lean.Cons(entry, state.Entries), NextKey: state.NextKey + 1}
}

func dominators(index uint, state EntryBuild, reached bool, empty lean.OrderedMap[uint64, bool]) lean.OrderedMap[uint64, bool] {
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
	initial := EntryBuild{Graph: graph, Reached: reachabilitymodel.Reachable(graph, count),
		Without: lean.Array[lean.OrderedMap[uint, bool]]{}, Entries: lean.List[Entry]{}, NextKey: 0}
	return lean.FoldN(count, lean.FoldN(count, initial, omitBlock), computeEntry).Entries
}
