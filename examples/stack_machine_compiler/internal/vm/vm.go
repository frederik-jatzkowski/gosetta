package vm

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
)

// Value is a typed runtime result. The field selected by Type carries its value.
type Value struct {
	Type types.Type
	Byte uint8
	Bool bool
}

type cell struct {
	Value Value
	Rest  lean.Box[cell]
}

type machine struct {
	Stack   lean.Box[cell]
	Halted  bool
	Failure string
}

// Run executes instructions until halt or the first fault.
//
//golean:export
func Run(program ir.Program) lean.Result[Value, syntax.CompileError] {
	initial := machine{Stack: lean.Box[cell]{}, Halted: false, Failure: ""}
	final := lean.FoldListUntil(program.Ops, initial, step).State
	if final.Failure != "" {
		return fail(final.Failure)
	}
	if !final.Halted {
		return fail("missing halt")
	}
	top := final.Stack.Get()
	if !final.Stack.IsSome() || top.Rest.IsSome() {
		return fail("expected one stack value at halt")
	}
	return lean.Ok[Value, syntax.CompileError](top.Value)
}

func fail(message string) lean.Result[Value, syntax.CompileError] {
	return lean.Err[Value](syntax.CompileError{Stage: "vm", Message: message})
}

func step(op ir.Op, current machine) lean.FoldControl[machine] {
	switch instr := op.Case().(type) {
	case ir.PushU8:
		return push(Value{Type: types.U8, Byte: instr.Value, Bool: false}, current.Stack)
	case ir.PushBool:
		return push(Value{Type: types.Bool, Byte: 0, Bool: instr.Value}, current.Stack)
	case ir.Halt:
		return lean.FoldControl[machine]{State: machine{Stack: current.Stack, Halted: true, Failure: ""}, Stop: true}
	case ir.Not:
		return negate(current.Stack)
	case ir.Add:
		return binary(op, current.Stack, types.U8)
	case ir.Sub:
		return binary(op, current.Stack, types.U8)
	case ir.Eq:
		return binary(op, current.Stack, types.U8)
	case ir.Lt:
		return binary(op, current.Stack, types.U8)
	case ir.And:
		return binary(op, current.Stack, types.Bool)
	}
	return fault("unknown instruction")
}

func push(value Value, rest lean.Box[cell]) lean.FoldControl[machine] {
	return lean.FoldControl[machine]{State: machine{Stack: lean.NewBox(cell{Value: value, Rest: rest}), Halted: false, Failure: ""}, Stop: false}
}

func fault(message string) lean.FoldControl[machine] {
	return lean.FoldControl[machine]{State: machine{Stack: lean.Box[cell]{}, Halted: false, Failure: message}, Stop: true}
}

func negate(stack lean.Box[cell]) lean.FoldControl[machine] {
	if !stack.IsSome() {
		return fault("stack underflow")
	}
	top := stack.Get()
	if top.Value.Type != types.Bool {
		return fault("not operand must be Bool")
	}
	return push(Value{Type: types.Bool, Byte: 0, Bool: !top.Value.Bool}, top.Rest)
}

func binary(op ir.Op, stack lean.Box[cell], required types.Type) lean.FoldControl[machine] {
	if !stack.IsSome() {
		return fault("stack underflow")
	}
	left := stack.Get()
	if !left.Rest.IsSome() {
		return fault("stack underflow")
	}
	right := left.Rest.Get()
	if left.Value.Type != required || right.Value.Type != required {
		return fault("wrong operand types")
	}
	return push(evaluate(op, left.Value, right.Value), right.Rest)
}

func evaluate(op ir.Op, left, right Value) Value {
	switch op.Case().(type) {
	case ir.Add:
		return Value{Type: types.U8, Byte: left.Byte + right.Byte, Bool: false}
	case ir.Sub:
		return Value{Type: types.U8, Byte: left.Byte - right.Byte, Bool: false}
	case ir.Eq:
		return Value{Type: types.Bool, Byte: 0, Bool: left.Byte == right.Byte}
	case ir.Lt:
		return Value{Type: types.Bool, Byte: 0, Bool: left.Byte < right.Byte}
	case ir.And:
		return Value{Type: types.Bool, Byte: 0, Bool: left.Bool && right.Bool}
	case ir.PushU8:
		return left
	case ir.PushBool:
		return left
	case ir.Not:
		return left
	case ir.Halt:
		return left
	}
	return left
}
