package eliminatemodel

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

func prependInstruction(inst machine.Instruction, code lean.List[machine.Instruction]) lean.List[machine.Instruction] {
	return lean.Cons(inst, code)
}

type blockFlow struct {
	Reverse    lean.List[machine.Instruction]
	Successors lean.List[uint]
}

type flowIndex struct {
	Blocks lean.Array[machine.Block]
	Flow   lean.Array[blockFlow]
	Valid  bool
}

func indexBlock(index uint, state flowIndex) flowIndex {
	block := machinecfg.BlockAt(state.Blocks, index)
	edges := machinecfg.CollectSuccessors(block.End, state.Blocks)
	reverse := lean.FoldList(block.Code, lean.List[machine.Instruction]{}, prependInstruction)
	return flowIndex{Blocks: state.Blocks, Flow: state.Flow.Push(blockFlow{Reverse: reverse, Successors: edges.Indices}),
		Valid: state.Valid && edges.Valid && machinecfg.LabelIndex(state.Blocks, block.Label) == index}
}

func writesWithoutReading(inst machine.Instruction) bool {
	switch node := inst.Case().(type) {
	case machine.Immediate:
		return true
	case machine.Memory:
		return node.Op == machine.Load
	case machine.Output:
		return false
	}
	return false
}

func needsAccumulator(inst machine.Instruction, _ bool) bool {
	// Every other machine instruction reads A, including arithmetic retained for its flags.
	return !writesWithoutReading(inst)
}

type liveOutScan struct {
	LiveIn lean.OrderedSet[uint]
	Live   bool
}

func mergeSuccessor(index uint, state liveOutScan) liveOutScan {
	return liveOutScan{LiveIn: state.LiveIn, Live: state.Live || state.LiveIn.Contains(index)}
}

func liveOut(flow blockFlow, liveIn lean.OrderedSet[uint]) bool {
	return lean.FoldList(flow.Successors, liveOutScan{LiveIn: liveIn, Live: false}, mergeSuccessor).Live
}

func flowAt(flow lean.Array[blockFlow], index uint) blockFlow {
	return flow.Get(index).UnwrapOr(blockFlow{Reverse: lean.List[machine.Instruction]{}, Successors: lean.List[uint]{}})
}

type liveness struct {
	Flow    lean.Array[blockFlow]
	LiveIn  lean.OrderedSet[uint]
	Changed bool
}

func visitBlock(index uint, state liveness) liveness {
	flow := flowAt(state.Flow, index)
	if !state.LiveIn.Contains(index) && lean.FoldList(flow.Reverse, liveOut(flow, state.LiveIn), needsAccumulator) {
		return liveness{Flow: state.Flow, LiveIn: state.LiveIn.Insert(index), Changed: true}
	}
	return state
}

func sweep(_ uint, state liveness) lean.FoldControl[liveness] {
	result := lean.FoldN(state.Flow.Size(), liveness{Flow: state.Flow, LiveIn: state.LiveIn, Changed: false}, visitBlock)
	return lean.FoldControl[liveness]{State: result, Stop: !result.Changed}
}

type codeRewrite struct {
	Code    lean.List[machine.Instruction]
	Live    bool
	Changed bool
}

func rewriteInstruction(inst machine.Instruction, state codeRewrite) codeRewrite {
	if writesWithoutReading(inst) {
		if !state.Live {
			return codeRewrite{Code: state.Code, Live: false, Changed: true}
		}
		return codeRewrite{Code: lean.Cons(inst, state.Code), Live: false, Changed: state.Changed}
	}
	return codeRewrite{Code: lean.Cons(inst, state.Code), Live: true, Changed: state.Changed}
}

type blockRewrite struct {
	Live     liveness
	Next     uint
	Reversed lean.List[machine.Block]
	Changed  bool
}

func rewriteBlock(block machine.Block, state blockRewrite) blockRewrite {
	flow := flowAt(state.Live.Flow, state.Next)
	code := lean.FoldList(flow.Reverse, codeRewrite{Code: lean.List[machine.Instruction]{}, Live: liveOut(flow, state.Live.LiveIn), Changed: false}, rewriteInstruction)
	return blockRewrite{Live: state.Live, Next: state.Next + 1,
		Reversed: lean.Cons(machine.MakeBlock(block.Label, code.Code, block.End), state.Reversed),
		Changed:  state.Changed || code.Changed}
}

func prependBlock(block machine.Block, blocks lean.List[machine.Block]) lean.List[machine.Block] {
	return lean.Cons(block, blocks)
}

type fragmentRewrite struct {
	Live     liveness
	Next     uint
	Reversed lean.List[machine.Fragment]
	Changed  bool
}

func rewriteFragment(fragment machine.Fragment, state fragmentRewrite) fragmentRewrite {
	empty := lean.List[machine.Block]{}
	blocks := lean.FoldList(fragment.Blocks, blockRewrite{Live: state.Live, Next: state.Next, Reversed: empty, Changed: false}, rewriteBlock)
	updated := machine.MakeFragment(lean.FoldList(blocks.Reversed, empty, prependBlock), fragment.Data)
	return fragmentRewrite{Live: state.Live, Next: blocks.Next, Reversed: lean.Cons(updated, state.Reversed), Changed: state.Changed || blocks.Changed}
}

func prependFragment(fragment machine.Fragment, fragments lean.List[machine.Fragment]) lean.List[machine.Fragment] {
	return lean.Cons(fragment, fragments)
}

//golean:export
func RewriteProgram(program machine.Program) lean.Option[machine.Program] {
	blocks := lean.FoldList(program.Fragments, lean.Array[machine.Block]{}, collectBlocks)
	index := lean.FoldN(blocks.Size(), flowIndex{Blocks: blocks, Flow: lean.Array[blockFlow]{}, Valid: true}, indexBlock)
	if !index.Valid {
		return lean.None[machine.Program]()
	}
	initial := liveness{Flow: index.Flow, LiveIn: lean.OrderedSet[uint]{}, Changed: false}
	// A changing sweep adds at least one fact, and there is at most one fact per block.
	live := lean.FoldNUntil(blocks.Size()+1, initial, sweep)
	if !live.Stop {
		return lean.None[machine.Program]()
	}
	empty := lean.List[machine.Fragment]{}
	result := lean.FoldList(program.Fragments, fragmentRewrite{Live: live.State, Next: 0, Reversed: empty, Changed: false}, rewriteFragment)
	if !result.Changed {
		return lean.None[machine.Program]()
	}
	return lean.Some(machine.MakeProgram(lean.FoldList(result.Reversed, empty, prependFragment)))
}
