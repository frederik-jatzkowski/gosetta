package removemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/redundantstores/internal/knownram/model"
)

type codeRewrite struct {
	Index    knownrammodel.Index
	Next     uint64
	Reversed lean.List[machine.Instruction]
	Changed  bool
}

func rewriteInstruction(inst machine.Instruction, state codeRewrite) codeRewrite {
	switch node := inst.Case().(type) {
	case machine.Memory:
		if node.Op == machine.Store && state.Index.Lookup(state.Next).UnwrapOr(false) {
			return codeRewrite{Index: state.Index, Next: state.Next + 1, Reversed: state.Reversed, Changed: true}
		}
	case machine.Immediate:
	case machine.Output:
	}
	return codeRewrite{Index: state.Index, Next: state.Next + 1, Reversed: lean.Cons(inst, state.Reversed), Changed: state.Changed}
}

func prependInstruction(inst machine.Instruction, code lean.List[machine.Instruction]) lean.List[machine.Instruction] {
	return lean.Cons(inst, code)
}

type blockRewrite struct {
	Index    knownrammodel.Index
	Next     uint64
	Reversed lean.List[machine.Block]
	Changed  bool
}

func rewriteBlock(block machine.Block, state blockRewrite) blockRewrite {
	empty := lean.List[machine.Instruction]{}
	// Each block entry owns a graph point before its first instruction.
	code := lean.FoldList(block.Code, codeRewrite{Index: state.Index, Next: state.Next + 1, Reversed: empty, Changed: false}, rewriteInstruction)
	updated := machine.MakeBlock(block.Label, lean.FoldList(code.Reversed, empty, prependInstruction), block.End)
	return blockRewrite{Index: state.Index, Next: code.Next, Reversed: lean.Cons(updated, state.Reversed), Changed: state.Changed || code.Changed}
}

func prependBlock(block machine.Block, blocks lean.List[machine.Block]) lean.List[machine.Block] {
	return lean.Cons(block, blocks)
}

type fragmentRewrite struct {
	Index    knownrammodel.Index
	Next     uint64
	Reversed lean.List[machine.Fragment]
	Changed  bool
}

func rewriteFragment(fragment machine.Fragment, state fragmentRewrite) fragmentRewrite {
	empty := lean.List[machine.Block]{}
	blocks := lean.FoldList(fragment.Blocks, blockRewrite{Index: state.Index, Next: state.Next, Reversed: empty, Changed: false}, rewriteBlock)
	updated := machine.MakeFragment(lean.FoldList(blocks.Reversed, empty, prependBlock), fragment.Data)
	return fragmentRewrite{Index: state.Index, Next: blocks.Next, Reversed: lean.Cons(updated, state.Reversed), Changed: state.Changed || blocks.Changed}
}

func prependFragment(fragment machine.Fragment, fragments lean.List[machine.Fragment]) lean.List[machine.Fragment] {
	return lean.Cons(fragment, fragments)
}

//golean:export
func RemoveRedundantStores(index knownrammodel.Index, program machine.Program) lean.Option[machine.Program] {
	empty := lean.List[machine.Fragment]{}
	result := lean.FoldList(program.Fragments, fragmentRewrite{Index: index, Next: 0, Reversed: empty, Changed: false}, rewriteFragment)
	if !result.Changed {
		return lean.None[machine.Program]()
	}
	return lean.Some(machine.MakeProgram(lean.FoldList(result.Reversed, empty, prependFragment)))
}
