package promotemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/internal/machinecfg"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/internal/ramliveness"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

func reachesEntry(target uint, found bool) bool {
	return found || target == 0
}

func checkIncoming(i uint, blocks lean.Array[ramliveness.BlockFlow]) lean.FoldControl[lean.Array[ramliveness.BlockFlow]] {
	flow := ramliveness.FlowAt(blocks, i)
	return lean.FoldControl[lean.Array[ramliveness.BlockFlow]]{
		State: blocks, Stop: lean.FoldList(flow.Successors, false, reachesEntry),
	}
}

type prefix struct {
	Data     lean.Array[machine.Data]
	Reversed lean.List[machine.Instruction]
	Values   lean.OrderedMap[uint, int64]
	Value    lean.Option[int64]
	Active   bool
	Changed  bool
}

func scanInstruction(inst machine.Instruction, state prefix) prefix {
	kept := lean.Cons(inst, state.Reversed)
	if state.Active {
		switch node := inst.Case().(type) {
		case machine.Immediate:
			if node.Value >= 0 && node.Value <= 15 {
				return prefix{Data: state.Data, Reversed: kept, Values: state.Values,
					Value: lean.Some(node.Value), Active: true, Changed: state.Changed}
			}
		case machine.Memory:
			if node.Op == machine.Store && state.Value.IsSome() {
				slot := ramliveness.SlotIndex(state.Data, node.Slot)
				values := state.Values.Insert(slot, state.Value.UnwrapOr(0))
				return prefix{Data: state.Data, Reversed: state.Reversed, Values: values,
					Value: state.Value, Active: true, Changed: true}
			}
		case machine.Output:
		}
	}
	return prefix{Data: state.Data, Reversed: kept, Values: state.Values,
		Value: state.Value, Active: false, Changed: state.Changed}
}

func prependInstruction(inst machine.Instruction, tail lean.List[machine.Instruction]) lean.List[machine.Instruction] {
	return lean.Cons(inst, tail)
}

type blockRewrite struct {
	Entry    machine.Block
	Reversed lean.List[machine.Block]
}

func replaceEntry(block machine.Block, state blockRewrite) blockRewrite {
	if block.Label.Equals(state.Entry.Label) {
		return blockRewrite{Entry: state.Entry, Reversed: lean.Cons(state.Entry, state.Reversed)}
	}
	return blockRewrite{Entry: state.Entry, Reversed: lean.Cons(block, state.Reversed)}
}

func prependBlock(block machine.Block, tail lean.List[machine.Block]) lean.List[machine.Block] {
	return lean.Cons(block, tail)
}

type dataRewrite struct {
	Data     lean.Array[machine.Data]
	Values   lean.OrderedMap[uint, int64]
	Reversed lean.List[machine.Data]
}

func replaceData(item machine.Data, state dataRewrite) dataRewrite {
	slot := ramliveness.SlotIndex(state.Data, item.Slot)
	value := state.Values.Find(slot).UnwrapOr(item.Value)
	return dataRewrite{Data: state.Data, Values: state.Values,
		Reversed: lean.Cons(machine.MakeData(item.Slot, value), state.Reversed)}
}

func prependData(item machine.Data, tail lean.List[machine.Data]) lean.List[machine.Data] {
	return lean.Cons(item, tail)
}

type fragments struct {
	Entry    machine.Block
	Data     lean.Array[machine.Data]
	Values   lean.OrderedMap[uint, int64]
	Reversed lean.List[machine.Fragment]
}

func rewriteFragment(fragment machine.Fragment, state fragments) fragments {
	noBlocks := lean.List[machine.Block]{}
	noData := lean.List[machine.Data]{}
	blocks := lean.FoldList(fragment.Blocks, blockRewrite{Entry: state.Entry, Reversed: noBlocks}, replaceEntry)
	data := lean.FoldList(fragment.Data, dataRewrite{Data: state.Data, Values: state.Values, Reversed: noData}, replaceData)
	updated := machine.MakeFragment(lean.FoldList(blocks.Reversed, noBlocks, prependBlock),
		lean.FoldList(data.Reversed, noData, prependData))
	return fragments{Entry: state.Entry, Data: state.Data, Values: state.Values, Reversed: lean.Cons(updated, state.Reversed)}
}

func prependFragment(fragment machine.Fragment, tail lean.List[machine.Fragment]) lean.List[machine.Fragment] {
	return lean.Cons(fragment, tail)
}

//golean:export
func RewriteProgram(program machine.Program) lean.Option[machine.Program] {
	index := ramliveness.IndexProgram(program)
	count := index.Layout.Blocks.Size()
	if !index.Valid || count == 0 || lean.FoldNUntil(count, index.Blocks, checkIncoming).Stop {
		return lean.None[machine.Program]()
	}
	entry := machinecfg.BlockAt(index.Layout.Blocks, 0)
	noCode := lean.List[machine.Instruction]{}
	scanned := lean.FoldList(entry.Code, prefix{
		Data: index.Layout.Data, Reversed: noCode, Values: lean.OrderedMap[uint, int64]{},
		Value: lean.None[int64](), Active: true, Changed: false,
	}, scanInstruction)
	if !scanned.Changed {
		return lean.None[machine.Program]()
	}
	updated := machine.MakeBlock(entry.Label, lean.FoldList(scanned.Reversed, noCode, prependInstruction), entry.End)
	empty := lean.List[machine.Fragment]{}
	result := lean.FoldList(program.Fragments, fragments{
		Entry: updated, Data: index.Layout.Data, Values: scanned.Values, Reversed: empty,
	}, rewriteFragment)
	return lean.Some(machine.MakeProgram(lean.FoldList(result.Reversed, empty, prependFragment)))
}
