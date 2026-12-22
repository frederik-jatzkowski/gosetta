package fusemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

type useSearch struct {
	Register    ssa.Register
	BranchBlock uint64
	Found       bool
}

func (s useSearch) read(register ssa.Register) useSearch {
	return useSearch{Register: s.Register, BranchBlock: s.BranchBlock, Found: s.Found || s.Register.Equals(register)}
}

func instructionUses(instruction ssa.Instruction, search useSearch) useSearch {
	switch node := instruction.Case().(type) {
	case ssa.Copy:
		return search.read(node.Source)
	case ssa.Binary:
		return search.read(node.Left).read(node.Right)
	case ssa.Not:
		return search.read(node.Operand)
	case ssa.Output:
		return search.read(node.Value)
	case ssa.StaticLiteral:
	case ssa.Literal:
	}
	return search
}

func argumentUses(argument ssa.Parameter, search useSearch) useSearch {
	return search.read(argument.Register)
}

func edgeUses(edge ssa.Edge, search useSearch) useSearch {
	return lean.FoldList(edge.Arguments, search, argumentUses)
}

func branchUses(yes, no ssa.Edge, search useSearch) useSearch {
	return edgeUses(no, edgeUses(yes, search))
}

func blockUses(block ssa.Block, search useSearch) useSearch {
	if search.Found {
		return search
	}
	code := lean.FoldList(block.Code, search, instructionUses)
	switch node := block.End.Case().(type) {
	case ssa.Jump:
		return edgeUses(node.Edge, code)
	case ssa.Branch:
		edges := branchUses(node.Yes, node.No, code)
		if block.ID != search.BranchBlock {
			return edges.read(node.Condition)
		}
		return edges
	case ssa.CompareBranch:
		return branchUses(node.Yes, node.No, code.read(node.Left).read(node.Right))
	case ssa.Halt:
	}
	return code
}

type splitCode struct {
	Reversed lean.List[ssa.Instruction]
	Last     lean.Option[ssa.Instruction]
}

func splitLast(instruction ssa.Instruction, state splitCode) splitCode {
	if state.Last.IsSome() {
		return splitCode{
			Reversed: lean.Cons(state.Last.UnwrapOr(ssa.Instruction{}), state.Reversed),
			Last:     lean.Some(instruction),
		}
	}
	return splitCode{Reversed: state.Reversed, Last: lean.Some(instruction)}
}

func prependInstruction(instruction ssa.Instruction, code lean.List[ssa.Instruction]) lean.List[ssa.Instruction] {
	return lean.Cons(instruction, code)
}

func fuseBranch(program ssa.Program, block ssa.Block, branch ssa.Branch) lean.Option[ssa.Block] {
	empty := lean.List[ssa.Instruction]{}
	code := lean.FoldList(block.Code, splitCode{Reversed: empty, Last: lean.None[ssa.Instruction]()}, splitLast)
	switch comparison := code.Last.UnwrapOr(ssa.Instruction{}).Case().(type) {
	case ssa.Binary:
		if comparison.Operator.IsComparison() && comparison.Result.Equals(branch.Condition) {
			search := useSearch{Register: comparison.Result, BranchBlock: block.ID, Found: false}
			if !lean.FoldList(program.Blocks, search, blockUses).Found {
				end := ssa.MakeCompareBranch(comparison.Operator, comparison.Left, comparison.Right, branch.Yes, branch.No)
				return lean.Some(ssa.MakeBlock(block.ID, block.Parameters, lean.FoldList(code.Reversed, empty, prependInstruction), end))
			}
		}
	case ssa.Copy:
	case ssa.Not:
	case ssa.Output:
	case ssa.StaticLiteral:
	case ssa.Literal:
	}
	return lean.None[ssa.Block]()
}

type rewrite struct {
	Original ssa.Program
	Reversed lean.List[ssa.Block]
	Changed  bool
}

func rewriteBlock(block ssa.Block, state rewrite) rewrite {
	switch end := block.End.Case().(type) {
	case ssa.Branch:
		result := fuseBranch(state.Original, block, end)
		return rewrite{Original: state.Original, Reversed: lean.Cons(result.UnwrapOr(block), state.Reversed),
			Changed: state.Changed || result.IsSome()}
	case ssa.CompareBranch:
	case ssa.Jump:
	case ssa.Halt:
	}
	return rewrite{Original: state.Original, Reversed: lean.Cons(block, state.Reversed), Changed: state.Changed}
}

func prependBlock(block ssa.Block, blocks lean.List[ssa.Block]) lean.List[ssa.Block] {
	return lean.Cons(block, blocks)
}

//golean:export
func RewriteProgram(program ssa.Program) lean.Option[ssa.Program] {
	empty := lean.List[ssa.Block]{}
	result := lean.FoldList(program.Blocks, rewrite{Original: program, Reversed: empty, Changed: false}, rewriteBlock)
	if !result.Changed {
		return lean.None[ssa.Program]()
	}
	return lean.Some(ssa.MakeProgram(lean.FoldList(result.Reversed, empty, prependBlock)))
}
