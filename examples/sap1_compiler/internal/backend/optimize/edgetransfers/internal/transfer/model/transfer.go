package transfermodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

type write struct {
	Scratch     machine.Slot
	Destination machine.Slot
}

type suffix struct {
	Code   lean.Array[machine.Instruction]
	Start  uint
	Writes lean.List[write]
	Count  uint
}

type move struct {
	Source      machine.Slot
	Destination machine.Slot
}

func memoryAt(code lean.Array[machine.Instruction], index uint, op machine.MemoryOp) lean.Option[machine.Slot] {
	inst := code.Get(index).UnwrapOr(machine.Instruction{})
	switch node := inst.Case().(type) {
	case machine.Memory:
		if node.Op == op {
			return lean.Some(node.Slot)
		}
	case machine.Immediate:
	case machine.Output:
	}
	return lean.None[machine.Slot]()
}

func scanWrite(_ uint, state suffix) lean.FoldControl[suffix] {
	stop := lean.FoldControl[suffix]{State: state, Stop: true}
	if state.Start < 2 {
		return stop
	}
	scratch := memoryAt(state.Code, state.Start-2, machine.Load)
	dest := memoryAt(state.Code, state.Start-1, machine.Store)
	s := scratch.UnwrapOr(machine.MakeZeroSlot())
	d := dest.UnwrapOr(machine.MakeZeroSlot())
	if !scratch.IsSome() || !dest.IsSome() || !s.IsScratch() || !d.IsRegister() {
		return stop
	}
	next := suffix{
		Code: state.Code, Start: state.Start - 2, Count: state.Count + 1,
		Writes: lean.Cons(write{Scratch: s, Destination: d}, state.Writes),
	}
	return lean.FoldControl[suffix]{State: next, Stop: false}
}

type slotUse struct {
	Slot         machine.Slot
	References   uint
	Declarations uint
}

func countReference(inst machine.Instruction, state slotUse) slotUse {
	switch node := inst.Case().(type) {
	case machine.Memory:
		if state.Slot.Equals(node.Slot) {
			return slotUse{Slot: state.Slot, References: state.References + 1, Declarations: state.Declarations}
		}
	case machine.Immediate:
	case machine.Output:
	}
	return state
}

func countBlock(block machine.Block, state slotUse) slotUse {
	return lean.FoldList(block.Code, state, countReference)
}

func countDeclaration(data machine.Data, state slotUse) slotUse {
	if state.Slot.Equals(data.Slot) {
		return slotUse{Slot: state.Slot, References: state.References, Declarations: state.Declarations + 1}
	}
	return state
}

func countFragment(fragment machine.Fragment, state slotUse) slotUse {
	code := lean.FoldList(fragment.Blocks, state, countBlock)
	return lean.FoldList(fragment.Data, code, countDeclaration)
}

type conflictCheck struct {
	Source      machine.Slot
	Destination machine.Slot
	Conflict    bool
}

func checkDestination(item write, state conflictCheck) conflictCheck {
	return conflictCheck{
		Source: state.Source, Destination: state.Destination,
		Conflict: state.Conflict || item.Destination.Equals(state.Source),
	}
}

func checkDuplicate(item move, state conflictCheck) conflictCheck {
	return conflictCheck{
		Source: state.Source, Destination: state.Destination,
		Conflict: state.Conflict || item.Destination.Equals(state.Destination),
	}
}

type matching struct {
	Original machine.Program
	Suffix   suffix
	Next     uint
	Moves    lean.List[move]
	Removed  lean.List[machine.Slot]
}

func matchSave(item write, state matching) lean.FoldControl[matching] {
	stop := lean.FoldControl[matching]{State: state, Stop: true}
	src := memoryAt(state.Suffix.Code, state.Next, machine.Load)
	dst := memoryAt(state.Suffix.Code, state.Next+1, machine.Store)
	source := src.UnwrapOr(machine.MakeZeroSlot())
	if !src.IsSome() || !source.IsRegister() || !dst.IsSome() || !item.Scratch.Equals(dst.UnwrapOr(machine.MakeZeroSlot())) {
		return stop
	}
	initial := conflictCheck{Source: source, Destination: item.Destination, Conflict: false}
	overlap := lean.FoldList(state.Suffix.Writes, initial, checkDestination)
	duplicate := lean.FoldList(state.Moves, overlap, checkDuplicate)
	if duplicate.Conflict {
		return stop
	}
	uses := lean.FoldList(state.Original.Fragments,
		slotUse{Slot: item.Scratch, References: 0, Declarations: 0}, countFragment)
	if uses.References != 2 || uses.Declarations != 1 {
		return stop
	}
	next := matching{
		Original: state.Original, Suffix: state.Suffix, Next: state.Next + 2,
		Moves:   lean.Cons(move{Source: source, Destination: item.Destination}, state.Moves),
		Removed: lean.Cons(item.Scratch, state.Removed),
	}
	return lean.FoldControl[matching]{State: next, Stop: false}
}

func pushInstruction(inst machine.Instruction, code lean.Array[machine.Instruction]) lean.Array[machine.Instruction] {
	return code.Push(inst)
}

func prependInstruction(inst machine.Instruction, code lean.List[machine.Instruction]) lean.List[machine.Instruction] {
	return lean.Cons(inst, code)
}

func prependMove(item move, code lean.List[machine.Instruction]) lean.List[machine.Instruction] {
	return lean.Cons(machine.MakeMemory(machine.Load, item.Source),
		lean.Cons(machine.MakeMemory(machine.Store, item.Destination), code))
}

type prefix struct {
	Code     lean.Array[machine.Instruction]
	Reversed lean.List[machine.Instruction]
}

func prependPrefix(index uint, state prefix) prefix {
	return prefix{Code: state.Code,
		Reversed: lean.Cons(state.Code.Get(index).UnwrapOr(machine.Instruction{}), state.Reversed)}
}

type blocks struct {
	Original machine.Program
	Reversed lean.List[machine.Block]
	Removed  lean.List[machine.Slot]
}

func rewriteBlock(block machine.Block, state blocks) blocks {
	unchanged := blocks{Original: state.Original, Reversed: lean.Cons(block, state.Reversed), Removed: state.Removed}
	switch block.End.Case().(type) {
	case machine.Jump:
		code := lean.FoldList(block.Code, lean.Array[machine.Instruction]{}, pushInstruction)
		// Lowering writes destinations at the end of the edge, in the same
		// order as it saved sources to scratch.
		initial := suffix{Code: code, Start: code.Size(), Writes: lean.List[write]{}, Count: 0}
		s := lean.FoldNUntil(code.Size(), initial, scanWrite).State
		saveWidth := s.Count + s.Count
		if saveWidth == 0 || saveWidth > s.Start {
			return unchanged
		}
		start := s.Start - saveWidth
		matches := matching{Original: state.Original, Suffix: s, Next: start,
			Moves: lean.List[move]{}, Removed: state.Removed}
		result := lean.FoldListUntil(s.Writes, matches, matchSave)
		// Keep the entire transfer sequence if any pair cannot be rewritten.
		if result.State.Next != s.Start {
			return unchanged
		}
		tail := lean.FoldList(result.State.Moves, lean.List[machine.Instruction]{}, prependMove)
		head := lean.FoldN(start, prefix{Code: code, Reversed: lean.List[machine.Instruction]{}}, prependPrefix)
		rewritten := machine.MakeBlock(block.Label, lean.FoldList(head.Reversed, tail, prependInstruction), block.End)
		return blocks{Original: state.Original, Reversed: lean.Cons(rewritten, state.Reversed), Removed: result.State.Removed}
	case machine.Fallthrough:
	case machine.Halt:
	case machine.Branch:
	}
	return unchanged
}

type fragments struct {
	Original machine.Program
	Reversed lean.List[machine.Fragment]
	Removed  lean.List[machine.Slot]
}

func rewriteFragment(fragment machine.Fragment, state fragments) fragments {
	empty := lean.List[machine.Block]{}
	result := lean.FoldList(fragment.Blocks, blocks{Original: state.Original, Reversed: empty, Removed: state.Removed}, rewriteBlock)
	updated := machine.MakeFragment(lean.FoldList(result.Reversed, empty, prependBlock), fragment.Data)
	return fragments{Original: state.Original, Reversed: lean.Cons(updated, state.Reversed), Removed: result.Removed}
}

func prependBlock(block machine.Block, list lean.List[machine.Block]) lean.List[machine.Block] {
	return lean.Cons(block, list)
}

type dataFilter struct {
	Removed  lean.List[machine.Slot]
	Reversed lean.List[machine.Data]
}

func matchSlot(item machine.Slot, slot machine.Slot) lean.FoldControl[machine.Slot] {
	return lean.FoldControl[machine.Slot]{State: slot, Stop: item.Equals(slot)}
}

func keepData(item machine.Data, state dataFilter) dataFilter {
	if lean.FoldListUntil(state.Removed, item.Slot, matchSlot).Stop {
		return state
	}
	return dataFilter{Removed: state.Removed, Reversed: lean.Cons(item, state.Reversed)}
}

func prependData(item machine.Data, data lean.List[machine.Data]) lean.List[machine.Data] {
	return lean.Cons(item, data)
}

func pruneData(fragment machine.Fragment, state fragments) fragments {
	empty := lean.List[machine.Data]{}
	kept := lean.FoldList(fragment.Data, dataFilter{Removed: state.Removed, Reversed: empty}, keepData)
	updated := machine.MakeFragment(fragment.Blocks, lean.FoldList(kept.Reversed, empty, prependData))
	return fragments{Original: state.Original, Reversed: lean.Cons(updated, state.Reversed), Removed: state.Removed}
}

//golean:export
func RewriteProgram(program machine.Program) lean.Option[machine.Program] {
	empty := lean.List[machine.Fragment]{}
	result := lean.FoldList(program.Fragments,
		fragments{Original: program, Reversed: empty, Removed: lean.List[machine.Slot]{}}, rewriteFragment)
	if result.Removed.IsEmpty() {
		return lean.None[machine.Program]()
	}
	pruned := lean.FoldList(result.Reversed,
		fragments{Original: program, Reversed: empty, Removed: result.Removed}, pruneData)
	return lean.Some(machine.MakeProgram(pruned.Reversed))
}
