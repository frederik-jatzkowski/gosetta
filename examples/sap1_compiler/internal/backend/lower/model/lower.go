package lowermodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

type Context struct {
	Parameters lean.OrderedMap[uint64, lean.Array[ssa.Parameter]]
}

//golean:export
func InitialContext(p ssa.Program) Context {
	initial := Context{Parameters: lean.OrderedMap[uint64, lean.Array[ssa.Parameter]]{}}
	return lean.FoldList(p.Blocks, initial, indexBlock)
}

func indexBlock(block ssa.Block, ctx Context) Context {
	params := lean.FoldList(block.Parameters, lean.Array[ssa.Parameter]{}, appendParameter)
	return Context{Parameters: ctx.Parameters.Insert(block.ID, params)}
}

func appendParameter(p ssa.Parameter, result lean.Array[ssa.Parameter]) lean.Array[ssa.Parameter] {
	return result.Push(p)
}

//golean:export
func Assemble(_ Context, blocks lean.List[machine.Fragment]) lean.Result[machine.Program, build.Diagnostics] {
	data := lean.Cons(machine.MakeData(zeroSlot(), 0), lean.List[machine.Data]{})
	globals := machine.MakeFragment(lean.List[machine.Block]{}, data)
	return lean.Ok[machine.Program, build.Diagnostics](machine.MakeProgram(lean.Cons(globals, blocks)))
}

//golean:export
func Unreachable(_ Context) lean.Result[machine.Fragment, build.Diagnostics] {
	d := build.NewDiagnostic("sap1", "sap1.unreachable_rule", "the block rule owns instruction selection", lean.None[build.SourceSpan]())
	return lean.Err[machine.Fragment](lean.Cons(d, build.Diagnostics{}))
}

//golean:export
func LowerBlock(ctx Context, block ssa.Block) lean.Result[machine.Fragment, build.Diagnostics] {
	start := Emitter{Label: entryLabel(block.ID), ReversedCode: lean.List[machine.Instruction]{},
		ReversedBlocks: lean.List[machine.Block]{}, ReversedData: lean.List[machine.Data]{}, Sequence: 0}
	declared := lean.FoldList(block.Parameters, start, declareParameter)
	code := lean.FoldList(block.Code, declared, lowerInstruction)
	result := lowerEnd(ctx, code, block.End)
	blocks := lean.FoldList(result.ReversedBlocks, lean.List[machine.Block]{}, prependBlock)
	data := lean.FoldList(result.ReversedData, lean.List[machine.Data]{}, prependData)
	return lean.Ok[machine.Fragment, build.Diagnostics](machine.MakeFragment(blocks, data))
}

type Emitter struct {
	Label          machine.Label
	ReversedCode   lean.List[machine.Instruction]
	ReversedBlocks lean.List[machine.Block]
	ReversedData   lean.List[machine.Data]
	Sequence       uint
}

func (e Emitter) withLabel(value machine.Label) Emitter {
	return Emitter{Label: value, ReversedCode: e.ReversedCode, ReversedBlocks: e.ReversedBlocks, ReversedData: e.ReversedData, Sequence: e.Sequence}
}

func (e Emitter) withReversedCode(value lean.List[machine.Instruction]) Emitter {
	return Emitter{Label: e.Label, ReversedCode: value, ReversedBlocks: e.ReversedBlocks, ReversedData: e.ReversedData, Sequence: e.Sequence}
}

func (e Emitter) withReversedBlocks(value lean.List[machine.Block]) Emitter {
	return Emitter{Label: e.Label, ReversedCode: e.ReversedCode, ReversedBlocks: value, ReversedData: e.ReversedData, Sequence: e.Sequence}
}

func (e Emitter) withReversedData(value lean.List[machine.Data]) Emitter {
	return Emitter{Label: e.Label, ReversedCode: e.ReversedCode, ReversedBlocks: e.ReversedBlocks, ReversedData: value, Sequence: e.Sequence}
}

func (e Emitter) withSequence(value uint) Emitter {
	return Emitter{Label: e.Label, ReversedCode: e.ReversedCode, ReversedBlocks: e.ReversedBlocks, ReversedData: e.ReversedData, Sequence: value}
}

func (e Emitter) emit(value machine.Instruction) Emitter {
	return e.withReversedCode(lean.Cons(value, e.ReversedCode))
}

func (e Emitter) data(slot machine.Slot, value int64) Emitter {
	return e.withReversedData(lean.Cons(machine.MakeData(slot, value), e.ReversedData))
}

func (e Emitter) finish(end machine.End) Emitter {
	code := lean.FoldList(e.ReversedCode, lean.List[machine.Instruction]{}, prependInstruction)
	block := machine.MakeBlock(e.Label, code, end)
	return e.withReversedBlocks(lean.Cons(block, e.ReversedBlocks)).withReversedCode(lean.List[machine.Instruction]{})
}

func prependInstruction(v machine.Instruction, tail lean.List[machine.Instruction]) lean.List[machine.Instruction] {
	return lean.Cons(v, tail)
}
func prependBlock(v machine.Block, tail lean.List[machine.Block]) lean.List[machine.Block] {
	return lean.Cons(v, tail)
}
func prependData(v machine.Data, tail lean.List[machine.Data]) lean.List[machine.Data] {
	return lean.Cons(v, tail)
}

func (e Emitter) memory(op machine.MemoryOp, slot machine.Slot) Emitter {
	return e.emit(machine.MakeMemory(op, slot))
}

func (e Emitter) storeResult(value ssa.Register) Emitter {
	addr := registerSlot(value)
	return e.memory(machine.Store, addr).data(addr, 0)
}

func declareParameter(value ssa.Parameter, e Emitter) Emitter {
	return e.data(registerSlot(value.Register), 0)
}

func entryLabel(id uint64) machine.Label { return machine.Label{Block: id, Sequence: 0, Role: 0} }

func registerSlot(value ssa.Register) machine.Slot {
	return machine.MakeRegisterSlot(value)
}

func zeroSlot() machine.Slot { return machine.MakeZeroSlot() }

func lowerInstruction(inst ssa.Instruction, e Emitter) Emitter {
	switch node := inst.Case().(type) {
	case ssa.Literal:
		return loadLiteral(e, node.Result, node.Value).storeResult(node.Result)
	case ssa.StaticLiteral:
		return e.data(registerSlot(node.Result), node.Value)
	case ssa.Copy:
		return e.memory(machine.Load, registerSlot(node.Source)).storeResult(node.Result)
	case ssa.Binary:
		return lowerBinary(e, node)
	case ssa.Not:
		return e.emit(machine.MakeImmediate(1)).memory(machine.Sub, registerSlot(node.Operand)).storeResult(node.Result)
	case ssa.Output:
		return e.memory(machine.Load, registerSlot(node.Value)).emit(machine.MakeOutput())
	}
	return e
}

func loadLiteral(e Emitter, result ssa.Register, value int64) Emitter {
	if value <= 15 {
		return e.emit(machine.MakeImmediate(value))
	}
	addr := machine.MakeLiteralSlot(result)
	return e.data(addr, value).memory(machine.Load, addr)
}

func lowerBinary(e Emitter, node ssa.Binary) Emitter {
	loaded := e.memory(machine.Load, registerSlot(node.Left))
	right := registerSlot(node.Right)
	if node.Operator == ssa.Add {
		return loaded.memory(machine.Add, right).storeResult(node.Result)
	}
	subtracted := loaded.memory(machine.Sub, right)
	if node.Operator == ssa.Sub {
		return subtracted.storeResult(node.Result)
	}
	return comparison(subtracted, node.Result, node.Operator)
}

func comparison(e Emitter, result ssa.Register, op ssa.Operator) Emitter {
	seq := e.Sequence + 1
	id := e.Label.Block
	no := machine.Label{Block: id, Sequence: seq, Role: 1}
	yes := machine.Label{Block: id, Sequence: seq, Role: 2}
	join := machine.Label{Block: id, Sequence: seq, Role: 3}
	branched := e.finish(compareBranch(op, yes, no)).withSequence(seq)
	addr := registerSlot(result)
	falseValue := branched.withLabel(no).emit(machine.MakeImmediate(0)).memory(machine.Store, addr)
	trueValue := falseValue.finish(machine.MakeJump(join)).withLabel(yes).emit(machine.MakeImmediate(1)).memory(machine.Store, addr)
	return trueValue.finish(machine.MakeJump(join)).withLabel(join).data(addr, 0)
}

func compareBranch(op ssa.Operator, yes, no machine.Label) machine.End {
	if op == ssa.Less {
		// Subtraction carry set means no borrow on the assumed target.
		return machine.MakeBranch(machine.Carry, no, yes)
	}
	if op == ssa.NotEqual {
		return machine.MakeBranch(machine.Zero, no, yes)
	}
	return machine.MakeBranch(machine.Zero, yes, no)
}
