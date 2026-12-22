package eliminatemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/internal/ramliveness"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

type codeRewrite struct {
	Data    lean.Array[machine.Data]
	Code    lean.List[machine.Instruction]
	Live    lean.OrderedSet[uint]
	Changed bool
}

func rewriteInstruction(inst machine.Instruction, state codeRewrite) codeRewrite {
	kept := lean.Cons(inst, state.Code)
	switch node := inst.Case().(type) {
	case machine.Memory:
		slot := ramliveness.SlotIndex(state.Data, node.Slot)
		write := node.Op == machine.Store
		if write && !state.Live.Contains(slot) {
			return codeRewrite{Data: state.Data, Code: state.Code, Live: state.Live, Changed: true}
		}
		live := ramliveness.TransferAccess(ramliveness.Access{Slot: slot, Write: write}, state.Live)
		return codeRewrite{Data: state.Data, Code: kept, Live: live, Changed: state.Changed}
	case machine.Immediate:
	case machine.Output:
	}
	return codeRewrite{Data: state.Data, Code: kept, Live: state.Live, Changed: state.Changed}
}

func prependInstruction(inst machine.Instruction, code lean.List[machine.Instruction]) lean.List[machine.Instruction] {
	return lean.Cons(inst, code)
}

type blockRewrite struct {
	Data     lean.Array[machine.Data]
	Live     ramliveness.Liveness
	Next     uint
	Reversed lean.List[machine.Block]
	Changed  bool
}

func rewriteBlock(block machine.Block, state blockRewrite) blockRewrite {
	empty := lean.List[machine.Instruction]{}
	reversed := lean.FoldList(block.Code, empty, prependInstruction)
	flow := ramliveness.FlowAt(state.Live.Blocks, state.Next)
	out := ramliveness.LiveOut(flow, state.Live.LiveIn, state.Live.Slots)
	code := lean.FoldList(reversed, codeRewrite{Data: state.Data, Code: empty, Live: out, Changed: false}, rewriteInstruction)
	updated := machine.MakeBlock(block.Label, code.Code, block.End)
	return blockRewrite{Data: state.Data, Live: state.Live, Next: state.Next + 1,
		Reversed: lean.Cons(updated, state.Reversed), Changed: state.Changed || code.Changed}
}

func prependBlock(block machine.Block, blocks lean.List[machine.Block]) lean.List[machine.Block] {
	return lean.Cons(block, blocks)
}

type fragmentRewrite struct {
	Data     lean.Array[machine.Data]
	Live     ramliveness.Liveness
	Next     uint
	Reversed lean.List[machine.Fragment]
	Changed  bool
}

func rewriteFragment(fragment machine.Fragment, state fragmentRewrite) fragmentRewrite {
	empty := lean.List[machine.Block]{}
	blocks := lean.FoldList(fragment.Blocks, blockRewrite{
		Data: state.Data, Live: state.Live, Next: state.Next, Reversed: empty, Changed: false,
	}, rewriteBlock)
	updated := machine.MakeFragment(lean.FoldList(blocks.Reversed, empty, prependBlock), fragment.Data)
	return fragmentRewrite{Data: state.Data, Live: state.Live, Next: blocks.Next,
		Reversed: lean.Cons(updated, state.Reversed), Changed: state.Changed || blocks.Changed}
}

func prependFragment(fragment machine.Fragment, fragments lean.List[machine.Fragment]) lean.List[machine.Fragment] {
	return lean.Cons(fragment, fragments)
}

//golean:export
func RewriteProgram(program machine.Program) lean.Option[machine.Program] {
	index := ramliveness.IndexProgram(program)
	if !index.Valid {
		return lean.None[machine.Program]()
	}
	live := ramliveness.Solve(index)
	if live.Changed {
		return lean.None[machine.Program]()
	}
	empty := lean.List[machine.Fragment]{}
	result := lean.FoldList(program.Fragments, fragmentRewrite{
		Data: index.Layout.Data, Live: live, Next: 0, Reversed: empty, Changed: false,
	}, rewriteFragment)
	if !result.Changed {
		return lean.None[machine.Program]()
	}
	return lean.Some(machine.MakeProgram(lean.FoldList(result.Reversed, empty, prependFragment)))
}
