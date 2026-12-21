package vm_test

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/vm"
)

func TestMalformedStackIR(t *testing.T) {
	for _, test := range []struct {
		message string
		ops     []ir.Op
	}{
		{"missing halt", []ir.Op{ir.MakePush(1)}},
		{"expected one stack value", []ir.Op{ir.MakeHalt()}},
		{"expected one stack value", []ir.Op{ir.MakePush(1), ir.MakePush(2), ir.MakeHalt()}},
		{"underflow in store", []ir.Op{ir.MakeStore(0), ir.MakeHalt()}},
		{"underflow in arithmetic", []ir.Op{ir.MakePush(1), ir.MakeAdd(), ir.MakeHalt()}},
		{"uninitialized slot", []ir.Op{ir.MakeLoad(0), ir.MakeHalt()}},
	} {
		t.Run(test.message, func(t *testing.T) {
			ops := lean.Nil[ir.Op]()
			for i := len(test.ops) - 1; i >= 0; i-- {
				ops = lean.Cons(test.ops[i], ops)
			}
			result := vm.Run(ir.MakeProgram(ops))
			err := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{}))
			if err.Stage != "vm" || !strings.Contains(err.Message, test.message) {
				t.Fatalf("got %v, want VM error containing %q", err, test.message)
			}
		})
	}
}
