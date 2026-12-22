package knownrammodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/redundantstores/internal/graph/model"
)

type bytes = lean.OrderedMap[uint, int64]

type known struct {
	RAM bytes
	A   lean.Option[int64]
}

func equalByte(left, right lean.Option[int64]) bool {
	return left.IsSome() && right.IsSome() && left.UnwrapOr(0) == right.UnwrapOr(0)
}

func transfer(point graphmodel.Point, in known) known {
	unknown := lean.None[int64]()
	if point.Kind == graphmodel.PointImmediate {
		if point.Value < 0 || point.Value > 15 {
			return known{RAM: in.RAM, A: unknown}
		}
		return known{RAM: in.RAM, A: lean.Some(point.Value)}
	}
	if point.Kind == graphmodel.PointLoad {
		return known{RAM: in.RAM, A: in.RAM.Find(point.Slot)}
	}
	if point.Kind == graphmodel.PointStore {
		if in.A.IsSome() {
			return known{RAM: in.RAM.Insert(point.Slot, in.A.UnwrapOr(0)), A: in.A}
		}
		return known{RAM: in.RAM.Erase(point.Slot), A: in.A}
	}
	if point.Kind == graphmodel.PointArithmetic {
		return known{RAM: in.RAM, A: unknown}
	}
	return in
}

func cellAt(graph graphmodel.Graph, i uint) graphmodel.Cell {
	return graph.Cells().Get(i).UnwrapOr(graphmodel.Cell{ID: 0, Slot: 0, Value: 0})
}

func pointAt(graph graphmodel.Graph, i uint) graphmodel.Point {
	return graph.Points().Get(i).UnwrapOr(graphmodel.Point{ID: 0, Kind: graphmodel.PointEntry, Slot: 0, Value: 0})
}

type ramMerge struct {
	Graph    graphmodel.Graph
	Incoming bytes
	RAM      bytes
	Changed  bool
}

func mergeCell(i uint, state ramMerge) ramMerge {
	slot := cellAt(state.Graph, i).Slot
	current := state.RAM.Find(slot)
	if current.IsSome() && !equalByte(current, state.Incoming.Find(slot)) {
		return ramMerge{Graph: state.Graph, Incoming: state.Incoming, RAM: state.RAM.Erase(slot), Changed: true}
	}
	return state
}

type flow struct {
	Graph   graphmodel.Graph
	Inputs  lean.OrderedMap[uint, known]
	Changed bool
}

func mergeInput(i uint, in known, state flow) flow {
	previous := state.Inputs.Find(i)
	if !previous.IsSome() {
		return flow{Graph: state.Graph, Inputs: state.Inputs.Insert(i, in), Changed: true}
	}
	old := previous.UnwrapOr(known{RAM: bytes{}, A: lean.None[int64]()})
	ram := lean.FoldN(state.Graph.Cells().Size(), ramMerge{
		Graph: state.Graph, Incoming: in.RAM, RAM: old.RAM, Changed: false,
	}, mergeCell)
	if old.A.IsSome() && !equalByte(old.A, in.A) {
		return flow{Graph: state.Graph, Inputs: state.Inputs.Insert(i, known{RAM: ram.RAM, A: lean.None[int64]()}), Changed: true}
	}
	if ram.Changed {
		return flow{Graph: state.Graph, Inputs: state.Inputs.Insert(i, known{RAM: ram.RAM, A: old.A}), Changed: true}
	}
	return state
}

type outgoing struct {
	Flow    flow
	Value   known
	Targets lean.Array[graphmodel.PointIndex]
}

func send(i uint, state outgoing) outgoing {
	target := state.Targets.Get(i).UnwrapOr(graphmodel.PointIndex(0))
	return outgoing{Flow: mergeInput(uint(target), state.Value, state.Flow), Value: state.Value, Targets: state.Targets}
}

func visit(i uint, state flow) flow {
	in := state.Inputs.Find(i)
	if !in.IsSome() {
		return state
	}
	value := transfer(pointAt(state.Graph, i), in.UnwrapOr(known{RAM: bytes{}, A: lean.None[int64]()}))
	edges := state.Graph.SuccessorFrom(graphmodel.PointIndex(i)).UnwrapOr(lean.Array[graphmodel.PointIndex]{})
	return lean.FoldN(edges.Size(), outgoing{Flow: state, Value: value, Targets: edges}, send).Flow
}

func sweep(_ uint, state flow) lean.FoldControl[flow] {
	result := lean.FoldN(state.Graph.Points().Size(), flow{Graph: state.Graph, Inputs: state.Inputs, Changed: false}, visit)
	return lean.FoldControl[flow]{State: result, Stop: !result.Changed}
}

func sweepsForFact(_ uint, state flow) lean.FoldControl[flow] {
	return lean.FoldNUntil(state.Graph.Points().Size(), state, sweep)
}

type initialRAM struct {
	Graph graphmodel.Graph
	RAM   bytes
}

func seedCell(i uint, state initialRAM) initialRAM {
	cell := cellAt(state.Graph, i)
	if cell.Value < 0 || cell.Value > 255 {
		return state
	}
	return initialRAM{Graph: state.Graph, RAM: state.RAM.Insert(cell.Slot, cell.Value)}
}

type Entry struct {
	Key  uint64
	Fact bool
}

type facts struct {
	Flow    flow
	Entries lean.List[Entry]
}

func collect(i uint, state facts) facts {
	point := pointAt(state.Flow.Graph, i)
	if point.Kind == graphmodel.PointStore {
		in := state.Flow.Inputs.Find(i).UnwrapOr(known{RAM: bytes{}, A: lean.None[int64]()})
		if equalByte(in.A, in.RAM.Find(point.Slot)) {
			return facts{Flow: state.Flow, Entries: lean.Cons(Entry{Key: point.ID, Fact: true}, state.Entries)}
		}
	}
	return state
}

//golean:export
func Compute(graph graphmodel.Graph) lean.List[Entry] {
	empty := lean.List[Entry]{}
	entry := graph.Entry().Get(0)
	if !entry.IsSome() {
		return empty
	}
	ram := lean.FoldN(graph.Cells().Size(), initialRAM{Graph: graph, RAM: bytes{}}, seedCell).RAM
	root := uint(entry.UnwrapOr(graphmodel.PointIndex(0)))
	start := known{RAM: ram, A: lean.None[int64]()}
	inputs := lean.OrderedMap[uint, known]{}.Insert(root, start)
	initial := flow{Graph: graph, Inputs: inputs, Changed: false}
	// Each point becomes reachable once and then loses each known byte at most once.
	result := lean.FoldNUntil(graph.Cells().Size()+2, initial, sweepsForFact)
	if result.Stop {
		return lean.FoldN(graph.Points().Size(), facts{Flow: result.State, Entries: empty}, collect).Entries
	}
	final := sweep(0, result.State)
	if !final.Stop {
		return empty
	}
	return lean.FoldN(graph.Points().Size(), facts{Flow: final.State, Entries: empty}, collect).Entries
}
