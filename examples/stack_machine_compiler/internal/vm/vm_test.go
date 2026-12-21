package vm

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
)

func TestFaults(t *testing.T) {
	for _, test := range []struct {
		name string
		ops  []ir.Op
		want string
	}{
		{"missing halt", []ir.Op{ir.MakePushU8(0)}, "missing halt"},
		{"empty stack", []ir.Op{ir.MakeHalt()}, "expected one stack value at halt"},
		{"extra value", []ir.Op{ir.MakePushU8(0), ir.MakePushU8(1), ir.MakeHalt()}, "expected one stack value at halt"},
		{"underflow", []ir.Op{ir.MakePushU8(0), ir.MakeAdd()}, "stack underflow"},
		{"bad operand", []ir.Op{ir.MakePushBool(true), ir.MakePushU8(0), ir.MakeSub()}, "wrong operand types"},
		{"and checks both operands", []ir.Op{ir.MakePushU8(0), ir.MakePushBool(false), ir.MakeAnd()}, "wrong operand types"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ops := lean.Nil[ir.Op]()
			for i := len(test.ops) - 1; i >= 0; i-- {
				ops = lean.Cons(test.ops[i], ops)
			}
			err := diagnosticstest.First(Run(ir.MakeProgram(ops)).Error().UnwrapOr(build.Diagnostics{}))
			if err.Stage != "vm" || err.Message != test.want {
				t.Fatalf("got %+v, want vm error %q", err, test.want)
			}
		})
	}
}
