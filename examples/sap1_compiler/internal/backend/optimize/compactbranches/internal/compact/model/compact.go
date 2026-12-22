package compactmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/internal/machinecfg"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

func pushBlock(block machine.Block, blocks lean.Array[machine.Block]) lean.Array[machine.Block] {
	return blocks.Push(block)
}

func collectBlocks(fragment machine.Fragment, blocks lean.Array[machine.Block]) lean.Array[machine.Block] {
	return lean.FoldList(fragment.Blocks, blocks, pushBlock)
}

type resolution struct {
	Blocks lean.Array[machine.Block]
	Index  uint
}

func followJump(_ uint, state resolution) lean.FoldControl[resolution] {
	block := machinecfg.BlockAt(state.Blocks, state.Index)
	if block.Code.IsEmpty() {
		switch node := block.End.Case().(type) {
		case machine.Jump:
			next := machinecfg.LabelIndex(state.Blocks, node.Target)
			return lean.FoldControl[resolution]{State: resolution{Blocks: state.Blocks, Index: next}, Stop: false}
		case machine.Fallthrough:
		case machine.Branch:
		case machine.Halt:
		}
	}
	return lean.FoldControl[resolution]{State: state, Stop: true}
}

func validBlock(index uint, blocks lean.Array[machine.Block]) bool {
	block := machinecfg.BlockAt(blocks, index)
	switch block.End.Case().(type) {
	case machine.Fallthrough:
		// This pass consumes the pre-layout IR. A second application can keep it as-is.
		return false
	case machine.Jump:
	case machine.Branch:
	case machine.Halt:
	}
	edges := machinecfg.CollectSuccessors(block.End, blocks)
	return edges.Valid && machinecfg.LabelIndex(blocks, block.Label) == index
}

type forwarding struct {
	Blocks  lean.Array[machine.Block]
	Targets lean.Array[uint]
}

func checkBlock(index uint, state forwarding) lean.FoldControl[forwarding] {
	return lean.FoldControl[forwarding]{State: state, Stop: !validBlock(index, state.Blocks)}
}

func resolveBlock(index uint, state forwarding) forwarding {
	result := lean.FoldNUntil(state.Blocks.Size(), resolution{Blocks: state.Blocks, Index: index}, followJump)
	if result.Stop {
		return forwarding{Blocks: state.Blocks, Targets: state.Targets.Push(result.State.Index)}
	}
	// A chain that did not stop in n steps repeats a block. Keep its original target.
	return forwarding{Blocks: state.Blocks, Targets: state.Targets.Push(index)}
}

func targetIndex(label machine.Label, state forwarding) uint {
	index := machinecfg.LabelIndex(state.Blocks, label)
	return state.Targets.Get(index).UnwrapOr(index)
}

type rewrittenEnd struct {
	End     machine.End
	Changed bool
}

func rewriteEnd(end machine.End, next uint, state forwarding) rewrittenEnd {
	switch node := end.Case().(type) {
	case machine.Jump:
		index := targetIndex(node.Target, state)
		label := machinecfg.BlockAt(state.Blocks, index).Label
		if index == next {
			return rewrittenEnd{End: machine.MakeFallthrough(label), Changed: true}
		}
		return rewrittenEnd{End: machine.MakeJump(label), Changed: !label.Equals(node.Target)}
	case machine.Branch:
		set := machinecfg.BlockAt(state.Blocks, targetIndex(node.Set, state)).Label
		clear := machinecfg.BlockAt(state.Blocks, targetIndex(node.Clear, state)).Label
		return rewrittenEnd{End: machine.MakeBranch(node.Flag, set, clear), Changed: !set.Equals(node.Set) || !clear.Equals(node.Clear)}
	case machine.Halt:
	case machine.Fallthrough:
	}
	return rewrittenEnd{End: end, Changed: false}
}

type blockRewrite struct {
	Forward forwarding
	Next    uint
	Blocks  lean.List[machine.Block]
	Changed bool
}

func rewriteBlock(block machine.Block, state blockRewrite) blockRewrite {
	index := machinecfg.LabelIndex(state.Forward.Blocks, block.Label)
	if index != 0 && state.Forward.Targets.Get(index).UnwrapOr(index) != index {
		return blockRewrite{Forward: state.Forward, Next: state.Next, Blocks: state.Blocks, Changed: true}
	}
	end := rewriteEnd(block.End, state.Next, state.Forward)
	updated := machine.MakeBlock(block.Label, block.Code, end.End)
	return blockRewrite{Forward: state.Forward, Next: index, Blocks: lean.Cons(updated, state.Blocks), Changed: state.Changed || end.Changed}
}

func prependBlock(block machine.Block, blocks lean.List[machine.Block]) lean.List[machine.Block] {
	return lean.Cons(block, blocks)
}

func prependFragment(fragment machine.Fragment, fragments lean.List[machine.Fragment]) lean.List[machine.Fragment] {
	return lean.Cons(fragment, fragments)
}

type fragmentRewrite struct {
	Forward   forwarding
	Next      uint
	Fragments lean.List[machine.Fragment]
	Changed   bool
}

func rewriteFragment(fragment machine.Fragment, state fragmentRewrite) fragmentRewrite {
	empty := lean.List[machine.Block]{}
	reverse := lean.FoldList(fragment.Blocks, empty, prependBlock)
	result := lean.FoldList(reverse, blockRewrite{Forward: state.Forward, Next: state.Next, Blocks: empty, Changed: false}, rewriteBlock)
	updated := machine.MakeFragment(result.Blocks, fragment.Data)
	return fragmentRewrite{Forward: state.Forward, Next: result.Next, Fragments: lean.Cons(updated, state.Fragments), Changed: state.Changed || result.Changed}
}

//golean:export
func RewriteProgram(program machine.Program) lean.Option[machine.Program] {
	blocks := lean.FoldList(program.Fragments, lean.Array[machine.Block]{}, collectBlocks)
	initial := forwarding{Blocks: blocks, Targets: lean.Array[uint]{}}
	if lean.FoldNUntil(blocks.Size(), initial, checkBlock).Stop {
		return lean.None[machine.Program]()
	}
	forward := lean.FoldN(blocks.Size(), initial, resolveBlock)
	empty := lean.List[machine.Fragment]{}
	reverse := lean.FoldList(program.Fragments, empty, prependFragment)
	result := lean.FoldList(reverse, fragmentRewrite{Forward: forward, Next: blocks.Size(), Fragments: empty, Changed: false}, rewriteFragment)
	if !result.Changed {
		return lean.None[machine.Program]()
	}
	return lean.Some(machine.MakeProgram(result.Fragments))
}
