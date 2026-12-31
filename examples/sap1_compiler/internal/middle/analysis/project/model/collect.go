package projectmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/graph/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

// Project collects the control flow between blocks. The first block is the entry.
//
//golean:export
func Project(program ssa.Program) graphmodel.GraphInput {
	reversed := lean.FoldList(program.Blocks, lean.List[ssa.Block]{}, prependBlock)
	return lean.FoldList(reversed, graphmodel.GraphInput{
		Blocks:    lean.List[graphmodel.Block]{},
		Successor: lean.List[graphmodel.SuccessorEdge]{},
		Entry:     lean.Cons(uint64(0), lean.List[uint64]{}),
	}, addBlock)
}

func prependBlock(block ssa.Block, rest lean.List[ssa.Block]) lean.List[ssa.Block] {
	return lean.Cons(block, rest)
}

func addBlock(block ssa.Block, rest graphmodel.GraphInput) graphmodel.GraphInput {
	return graphmodel.GraphInput{
		Blocks:    lean.Cons(graphmodel.Block{ID: block.ID}, rest.Blocks),
		Successor: addSuccessors(block, rest.Successor),
		Entry:     rest.Entry,
	}
}

func addSuccessors(block ssa.Block, rest lean.List[graphmodel.SuccessorEdge]) lean.List[graphmodel.SuccessorEdge] {
	switch end := block.End.Case().(type) {
	case ssa.Halt:
		return rest
	case ssa.Jump:
		return lean.Cons(graphmodel.SuccessorEdge{From: block.ID, To: end.Edge.Target}, rest)
	case ssa.Branch:
		return addBranch(block.ID, end.Yes, end.No, rest)
	case ssa.CompareBranch:
		return addBranch(block.ID, end.Yes, end.No, rest)
	}
	return rest
}

func addBranch(from uint64, yes, no ssa.Edge, rest lean.List[graphmodel.SuccessorEdge]) lean.List[graphmodel.SuccessorEdge] {
	edges := lean.Cons(graphmodel.SuccessorEdge{From: from, To: no.Target}, rest)
	return lean.Cons(graphmodel.SuccessorEdge{From: from, To: yes.Target}, edges)
}
