package reachabilitymodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/graph/model"
)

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

// Reachable returns graph vertex positions reachable from entry while omitting skip.
// A skip value equal to the vertex count omits no vertex.
//
//golean:export
func Reachable(graph graphmodel.Graph, skip uint) lean.OrderedMap[uint, bool] {
	state := Reachability{Graph: graph, Skip: skip, Reached: lean.OrderedMap[uint, bool]{}}
	entry := graph.Entry().Get(0).UnwrapOr(graphmodel.BlockIndex(skip))
	return lean.FoldN(graph.Blocks().Size(), discover(state, uint(entry)), scan).Reached
}

type Entry struct {
	Key  uint64
	Fact bool
}

type facts struct {
	Graph   graphmodel.Graph
	Reached lean.OrderedMap[uint, bool]
	Entries lean.List[Entry]
}

func collect(index uint, state facts) facts {
	block := state.Graph.Blocks().Get(index).UnwrapOr(graphmodel.Block{ID: 0})
	entry := Entry{Key: block.ID, Fact: state.Reached.Find(index).UnwrapOr(false)}
	return facts{Graph: state.Graph, Reached: state.Reached, Entries: lean.Cons(entry, state.Entries)}
}

// Compute indexes reachability by SSA block ID.
//
//golean:export
func Compute(graph graphmodel.Graph) lean.List[Entry] {
	count := graph.Blocks().Size()
	return lean.FoldN(count, facts{
		Graph: graph, Reached: Reachable(graph, count), Entries: lean.List[Entry]{},
	}, collect).Entries
}
