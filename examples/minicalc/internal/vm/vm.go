package vm

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
)

type machine struct {
	stack   []int64
	slots   map[uint32]int64
	halted  bool
	failure string
}

// Run executes a stack IR program and returns its single result.
func Run(program ir.Program) lean.Result[int64, syntax.CompileError] {
	initial := machine{slots: make(map[uint32]int64)}
	final := lean.FoldListUntil(program.Ops, initial, step).State
	if final.failure != "" {
		return fail(final.failure)
	}
	if !final.halted {
		return fail("missing halt")
	}
	if len(final.stack) != 1 {
		return fail("expected one stack value at halt")
	}
	return lean.Ok[int64, syntax.CompileError](final.stack[0])
}

func fail(message string) lean.Result[int64, syntax.CompileError] {
	return lean.Err[int64](syntax.CompileError{Stage: "vm", Message: message})
}

func step(op ir.Op, vm machine) lean.FoldControl[machine] {
	switch value := op.Case().(type) {
	case ir.Push:
		vm.stack = append(vm.stack, value.Value)
	case ir.Load:
		local, ok := vm.slots[value.Slot]
		if !ok {
			vm.failure = "load from an uninitialized slot"
			break
		}
		vm.stack = append(vm.stack, local)
	case ir.Store:
		if len(vm.stack) == 0 {
			vm.failure = "stack underflow in store"
			break
		}
		top := len(vm.stack) - 1
		vm.slots[value.Slot] = vm.stack[top]
		vm.stack = vm.stack[:top]
	case ir.Add:
		vm.binary(false)
	case ir.Mul:
		vm.binary(true)
	case ir.Halt:
		vm.halted = true
	}
	return lean.FoldControl[machine]{State: vm, Stop: vm.halted || vm.failure != ""}
}

func (vm *machine) binary(multiply bool) {
	if len(vm.stack) < 2 {
		vm.failure = "stack underflow in arithmetic"
		return
	}
	right := len(vm.stack) - 1
	left := right - 1
	if multiply {
		vm.stack[left] *= vm.stack[right]
	} else {
		vm.stack[left] += vm.stack[right]
	}
	vm.stack = vm.stack[:right]
}
