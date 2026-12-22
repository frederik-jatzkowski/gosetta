package projectmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/internal/machinecfg"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/internal/ramliveness"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/redundantstores/internal/graph/model"
)

type points struct {
	Data     lean.Array[machine.Data]
	Reversed lean.List[graphmodel.Point]
	Next     uint64
}

func instructionPoint(inst machine.Instruction, id uint64, data lean.Array[machine.Data]) graphmodel.Point {
	switch node := inst.Case().(type) {
	case machine.Immediate:
		return graphmodel.Point{ID: id, Kind: graphmodel.PointImmediate, Slot: 0, Value: node.Value}
	case machine.Memory:
		slot := ramliveness.SlotIndex(data, node.Slot)
		if node.Op == machine.Load {
			return graphmodel.Point{ID: id, Kind: graphmodel.PointLoad, Slot: slot, Value: 0}
		}
		if node.Op == machine.Store {
			return graphmodel.Point{ID: id, Kind: graphmodel.PointStore, Slot: slot, Value: 0}
		}
		return graphmodel.Point{ID: id, Kind: graphmodel.PointArithmetic, Slot: slot, Value: 0}
	case machine.Output:
	}
	return graphmodel.Point{ID: id, Kind: graphmodel.PointOutput, Slot: 0, Value: 0}
}

func addInstruction(inst machine.Instruction, state points) points {
	point := instructionPoint(inst, state.Next, state.Data)
	return points{Data: state.Data, Reversed: lean.Cons(point, state.Reversed), Next: state.Next + 1}
}

func addBlock(i uint, state blockPoints) blockPoints {
	point := graphmodel.Point{ID: state.Points.Next, Kind: graphmodel.PointEntry, Slot: 0, Value: 0}
	start := points{Data: state.Points.Data, Reversed: lean.Cons(point, state.Points.Reversed), Next: point.ID + 1}
	block := machinecfg.BlockAt(state.Blocks, i)
	return blockPoints{Blocks: state.Blocks, Points: lean.FoldList(block.Code, start, addInstruction)}
}

type blockPoints struct {
	Blocks lean.Array[machine.Block]
	Points points
}

func prependPoint(point graphmodel.Point, tail lean.List[graphmodel.Point]) lean.List[graphmodel.Point] {
	return lean.Cons(point, tail)
}

//golean:export
func Points(program machine.Program) lean.List[graphmodel.Point] {
	index := ramliveness.IndexProgram(program)
	empty := lean.List[graphmodel.Point]{}
	if !index.Valid {
		return empty
	}
	result := lean.FoldN(index.Layout.Blocks.Size(), blockPoints{
		Blocks: index.Layout.Blocks, Points: points{Data: index.Layout.Data, Reversed: empty, Next: 0},
	}, addBlock)
	return lean.FoldList(result.Points.Reversed, empty, prependPoint)
}

type cells struct {
	Next     uint64
	Data     lean.Array[machine.Data]
	Reversed lean.List[graphmodel.Cell]
}

func addCell(i uint, state cells) cells {
	item := state.Data.Get(i).UnwrapOr(machine.MakeData(machine.MakeZeroSlot(), 0))
	cell := graphmodel.Cell{ID: state.Next, Slot: i, Value: item.Value}
	return cells{Next: state.Next + 1, Data: state.Data, Reversed: lean.Cons(cell, state.Reversed)}
}

func prependCell(cell graphmodel.Cell, tail lean.List[graphmodel.Cell]) lean.List[graphmodel.Cell] {
	return lean.Cons(cell, tail)
}

//golean:export
func Cells(program machine.Program) lean.List[graphmodel.Cell] {
	index := ramliveness.IndexProgram(program)
	empty := lean.List[graphmodel.Cell]{}
	if !index.Valid {
		return empty
	}
	result := lean.FoldN(index.Layout.Data.Size(), cells{Next: 0, Data: index.Layout.Data, Reversed: empty}, addCell)
	return lean.FoldList(result.Reversed, empty, prependCell)
}

func countInstruction(_ machine.Instruction, count uint64) uint64 {
	return count + 1
}

type entries struct {
	Blocks lean.Array[machine.Block]
	IDs    lean.Array[uint64]
	Next   uint64
}

func addEntry(i uint, state entries) entries {
	block := machinecfg.BlockAt(state.Blocks, i)
	next := lean.FoldList(block.Code, state.Next+1, countInstruction)
	return entries{Blocks: state.Blocks, IDs: state.IDs.Push(state.Next), Next: next}
}

type edges struct {
	EntryIDs lean.Array[uint64]
	Reversed lean.List[graphmodel.SuccessorEdge]
	From     uint64
}

func addInstructionEdge(_ machine.Instruction, state edges) edges {
	edge := graphmodel.SuccessorEdge{From: state.From, To: state.From + 1}
	return edges{EntryIDs: state.EntryIDs, Reversed: lean.Cons(edge, state.Reversed), From: edge.To}
}

func addSuccessor(to uint, state edges) edges {
	edge := graphmodel.SuccessorEdge{From: state.From, To: state.EntryIDs.Get(to).UnwrapOr(uint64(0))}
	return edges{EntryIDs: state.EntryIDs, Reversed: lean.Cons(edge, state.Reversed), From: state.From}
}

type blockEdges struct {
	Index ramliveness.FlowIndex
	Edges edges
}

func addBlockEdges(i uint, state blockEdges) blockEdges {
	block := machinecfg.BlockAt(state.Index.Layout.Blocks, i)
	flow := ramliveness.FlowAt(state.Index.Blocks, i)
	start := edges{EntryIDs: state.Edges.EntryIDs, Reversed: state.Edges.Reversed, From: state.Edges.EntryIDs.Get(i).UnwrapOr(uint64(0))}
	code := lean.FoldList(block.Code, start, addInstructionEdge)
	return blockEdges{Index: state.Index, Edges: lean.FoldList(flow.Successors, code, addSuccessor)}
}

func prependEdge(edge graphmodel.SuccessorEdge, tail lean.List[graphmodel.SuccessorEdge]) lean.List[graphmodel.SuccessorEdge] {
	return lean.Cons(edge, tail)
}

//golean:export
func Successors(program machine.Program) lean.List[graphmodel.SuccessorEdge] {
	index := ramliveness.IndexProgram(program)
	empty := lean.List[graphmodel.SuccessorEdge]{}
	if !index.Valid {
		return empty
	}
	ids := lean.FoldN(index.Layout.Blocks.Size(), entries{
		Blocks: index.Layout.Blocks, IDs: lean.Array[uint64]{}, Next: 0,
	}, addEntry)
	result := lean.FoldN(index.Layout.Blocks.Size(), blockEdges{
		Index: index, Edges: edges{EntryIDs: ids.IDs, Reversed: empty, From: 0},
	}, addBlockEdges)
	return lean.FoldList(result.Edges.Reversed, empty, prependEdge)
}

//golean:export
func Entry(program machine.Program) lean.List[uint64] {
	index := ramliveness.IndexProgram(program)
	empty := lean.List[uint64]{}
	if !index.Valid || index.Layout.Blocks.Size() == 0 {
		return empty
	}
	return lean.Cons(uint64(0), empty)
}
