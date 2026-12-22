package projectmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/graph/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

//golean:export
func Blocks(block ssa.Block) lean.List[graphmodel.Block] {
	return lean.Cons(graphmodel.Block{ID: block.ID}, lean.List[graphmodel.Block]{})
}

//golean:export
func Successors(block ssa.Block) lean.List[graphmodel.SuccessorEdge] {
	empty := lean.List[graphmodel.SuccessorEdge]{}
	switch end := block.End.Case().(type) {
	case ssa.Halt:
		return empty
	case ssa.Jump:
		return lean.Cons(graphmodel.SuccessorEdge{From: block.ID, To: end.Edge.Target}, empty)
	case ssa.Branch:
		no := lean.Cons(graphmodel.SuccessorEdge{From: block.ID, To: end.No.Target}, empty)
		return lean.Cons(graphmodel.SuccessorEdge{From: block.ID, To: end.Yes.Target}, no)
	case ssa.CompareBranch:
		no := lean.Cons(graphmodel.SuccessorEdge{From: block.ID, To: end.No.Target}, empty)
		return lean.Cons(graphmodel.SuccessorEdge{From: block.ID, To: end.Yes.Target}, no)
	}
	return empty
}

//golean:export
func Entry(_ ssa.Program) lean.List[uint64] { return lean.Cons(uint64(0), lean.List[uint64]{}) }
