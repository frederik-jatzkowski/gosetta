package propagatemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

type alias struct {
	Result ssa.Register
	Source ssa.Register
}

type aliases struct {
	Entries lean.List[alias]
	Count   uint
}

func collectInstruction(instruction ssa.Instruction, copies aliases) aliases {
	switch node := instruction.Case().(type) {
	case ssa.Copy:
		entry := alias{Result: node.Result, Source: node.Source}
		return aliases{Entries: lean.Cons(entry, copies.Entries), Count: copies.Count + 1}
	case ssa.StaticLiteral:
	case ssa.Literal:
	case ssa.Binary:
	case ssa.Not:
	case ssa.Output:
	}
	return copies
}

func collectBlock(block ssa.Block, copies aliases) aliases {
	return lean.FoldList(block.Code, copies, collectInstruction)
}

type lookup struct {
	Register ssa.Register
	Source   lean.Option[ssa.Register]
}

func findSource(entry alias, state lookup) lean.FoldControl[lookup] {
	if entry.Result.Equals(state.Register) {
		return lean.FoldControl[lookup]{
			State: lookup{Register: state.Register, Source: lean.Some(entry.Source)},
			Stop:  true,
		}
	}
	return lean.FoldControl[lookup]{State: state, Stop: false}
}

type resolution struct {
	Entries  lean.List[alias]
	Register ssa.Register
}

func followAlias(_ uint, state resolution) lean.FoldControl[resolution] {
	initial := lookup{Register: state.Register, Source: lean.None[ssa.Register]()}
	source := lean.FoldListUntil(state.Entries, initial, findSource).State.Source
	return lean.FoldControl[resolution]{
		State: resolution{Entries: state.Entries, Register: source.UnwrapOr(state.Register)},
		Stop:  !source.IsSome(),
	}
}

func (copies aliases) resolve(register ssa.Register) ssa.Register {
	initial := resolution{Entries: copies.Entries, Register: register}
	return lean.FoldNUntil(copies.Count, initial, followAlias).State.Register
}

type codeRewrite struct {
	Copies   aliases
	Reversed lean.List[ssa.Instruction]
}

func rewriteInstruction(instruction ssa.Instruction, state codeRewrite) codeRewrite {
	copies := state.Copies
	switch node := instruction.Case().(type) {
	case ssa.Copy:
		return state
	case ssa.Binary:
		rewritten := ssa.MakeBinary(node.Result, node.Operator, copies.resolve(node.Left), copies.resolve(node.Right))
		return codeRewrite{Copies: copies, Reversed: lean.Cons(rewritten, state.Reversed)}
	case ssa.Not:
		rewritten := ssa.MakeNot(node.Result, copies.resolve(node.Operand))
		return codeRewrite{Copies: copies, Reversed: lean.Cons(rewritten, state.Reversed)}
	case ssa.Output:
		rewritten := ssa.MakeOutput(copies.resolve(node.Value))
		return codeRewrite{Copies: copies, Reversed: lean.Cons(rewritten, state.Reversed)}
	case ssa.StaticLiteral:
	case ssa.Literal:
	}
	return codeRewrite{Copies: copies, Reversed: lean.Cons(instruction, state.Reversed)}
}

type edgeRewrite struct {
	Copies   aliases
	Reversed lean.List[ssa.Parameter]
}

func rewriteArgument(argument ssa.Parameter, state edgeRewrite) edgeRewrite {
	rewritten := ssa.MakeParameter(state.Copies.resolve(argument.Register))
	return edgeRewrite{Copies: state.Copies, Reversed: lean.Cons(rewritten, state.Reversed)}
}

func rewriteEdge(edge ssa.Edge, copies aliases) ssa.Edge {
	empty := lean.List[ssa.Parameter]{}
	result := lean.FoldList(edge.Arguments, edgeRewrite{Copies: copies, Reversed: empty}, rewriteArgument)
	return ssa.MakeEdge(edge.Target, lean.FoldList(result.Reversed, empty, prependArgument))
}

func rewriteEnd(end ssa.End, copies aliases) ssa.End {
	switch node := end.Case().(type) {
	case ssa.Jump:
		return ssa.MakeJump(rewriteEdge(node.Edge, copies))
	case ssa.Branch:
		return ssa.MakeBranch(copies.resolve(node.Condition), rewriteEdge(node.Yes, copies), rewriteEdge(node.No, copies))
	case ssa.CompareBranch:
		return ssa.MakeCompareBranch(node.Operator, copies.resolve(node.Left), copies.resolve(node.Right),
			rewriteEdge(node.Yes, copies), rewriteEdge(node.No, copies))
	case ssa.Halt:
	}
	return end
}

type programRewrite struct {
	Copies   aliases
	Reversed lean.List[ssa.Block]
}

func rewriteBlock(block ssa.Block, state programRewrite) programRewrite {
	empty := lean.List[ssa.Instruction]{}
	result := lean.FoldList(block.Code, codeRewrite{Copies: state.Copies, Reversed: empty}, rewriteInstruction)
	code := lean.FoldList(result.Reversed, empty, prependInstruction)
	rewritten := ssa.MakeBlock(block.ID, block.Parameters, code, rewriteEnd(block.End, state.Copies))
	return programRewrite{Copies: state.Copies, Reversed: lean.Cons(rewritten, state.Reversed)}
}

func prependArgument(argument ssa.Parameter, arguments lean.List[ssa.Parameter]) lean.List[ssa.Parameter] {
	return lean.Cons(argument, arguments)
}

func prependInstruction(instruction ssa.Instruction, code lean.List[ssa.Instruction]) lean.List[ssa.Instruction] {
	return lean.Cons(instruction, code)
}

func prependBlock(block ssa.Block, blocks lean.List[ssa.Block]) lean.List[ssa.Block] {
	return lean.Cons(block, blocks)
}

// RewriteProgram propagates copies in valid SSA, where definition dominance
// ensures that copy chains terminate and their sources dominate rewritten uses.
//
//golean:export
func RewriteProgram(program ssa.Program) lean.Option[ssa.Program] {
	copies := lean.FoldList(program.Blocks, aliases{Entries: lean.List[alias]{}, Count: 0}, collectBlock)
	if copies.Count == 0 {
		return lean.None[ssa.Program]()
	}
	empty := lean.List[ssa.Block]{}
	result := lean.FoldList(program.Blocks, programRewrite{Copies: copies, Reversed: empty}, rewriteBlock)
	return lean.Some(ssa.MakeProgram(lean.FoldList(result.Reversed, empty, prependBlock)))
}
