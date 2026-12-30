package compiler

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/vm"
)

func TestCompileAndRun(t *testing.T) {
	for _, test := range []struct {
		source string
		want   vm.Value
	}{
		{"0", vm.Value{Type: types.U8}},
		{"255", vm.Value{Type: types.U8, Byte: 255}},
		{"true", vm.Value{Type: types.Bool, Bool: true}},
		{"false", vm.Value{Type: types.Bool}},
		{"add 255 1", vm.Value{Type: types.U8}},
		{"sub 1 2", vm.Value{Type: types.U8, Byte: 255}},
		{"eq 1 2", vm.Value{Type: types.Bool}},
		{"lt 1 2", vm.Value{Type: types.Bool, Bool: true}},
		{"lt 2 1", vm.Value{Type: types.Bool}},
		{"and false not false", vm.Value{Type: types.Bool}},
		{"and eq add 255 1 0 not false", vm.Value{Type: types.Bool, Bool: true}},
	} {
		t.Run(test.source, func(t *testing.T) {
			compiled := Compile(build.DefaultSettings(), lean.ByteArrayFromBytes([]byte(test.source)))
			if compiled.IsErr() {
				t.Fatalf("compile: %+v", compiled.Error().UnwrapOr(build.Diagnostics{}))
			}
			executed := vm.Run(compiled.Value().UnwrapOr(ir.Program{}))
			if executed.IsErr() || executed.Value().UnwrapOr(vm.Value{}) != test.want {
				t.Fatalf("run: value %+v, error %+v, want %+v", executed.Value().UnwrapOr(vm.Value{}), executed.Error().UnwrapOr(build.Diagnostics{}), test.want)
			}
		})
	}
}

func TestConstantFoldingIterationLimit(t *testing.T) {
	tests := []struct {
		level uint
		adds  int
	}{
		{level: 0, adds: 5},
		{level: 1, adds: 2},
		{level: 3, adds: 0},
	}
	source := lean.ByteArrayFromBytes([]byte("add add add add add 1 2 3 4 5 6"))
	for _, test := range tests {
		compiled := Compile(build.Settings{OptimizationLevel: test.level}, source)
		if compiled.IsErr() {
			t.Fatalf("level %d: %v", test.level, compiled.Error())
		}
		program := compiled.Value().UnwrapOr(ir.Program{})
		adds := lean.FoldList(program.Ops, 0, func(op ir.Op, count int) int {
			if _, ok := op.Case().(ir.Add); ok {
				return count + 1
			}
			return count
		})
		if adds != test.adds {
			t.Errorf("level %d: got %d additions, want %d", test.level, adds, test.adds)
		}
		if got := vm.Run(program).Value().UnwrapOr(vm.Value{}); got != (vm.Value{Type: types.U8, Byte: 21}) {
			t.Errorf("level %d: got %+v, want byte 21", test.level, got)
		}
	}
}

func TestRejectInvalidSource(t *testing.T) {
	for _, test := range []struct {
		source  string
		stage   string
		message string
	}{
		{"", "syntax", ""},
		{"add 1", "syntax", ""},
		{"true 0", "syntax", ""},
		{"notfalse", "syntax", ""},
		{"add 01 2", "syntax", ""},
		{"@", "syntax", ""},
		{"999999999999999999999999999", "numbered", "integer literal must be between 0 and 255"},
		{"256", "typed", "integer literal must be between 0 and 255"},
		{"add true 1", "typed", "arithmetic operands must be U8"},
		{"eq false true", "typed", "comparison operands must be U8"},
		{"not 0", "typed", "not operand must be Bool"},
		{"and false 0", "typed", "and operands must be Bool"},
		{"and not 1 add false 1", "typed", "not operand must be Bool"},
	} {
		t.Run(test.source, func(t *testing.T) {
			result := Compile(build.DefaultSettings(), lean.ByteArrayFromBytes([]byte(test.source)))
			err := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{}))
			if !result.IsErr() || err.Stage != test.stage || (test.message != "" && err.Message != test.message) {
				t.Fatalf("got %+v, want stage %q and message %q", err, test.stage, test.message)
			}
		})
	}
}

func TestCompileFoldsAddition(t *testing.T) {
	result := Compile(build.DefaultSettings(), lean.ByteArrayFromBytes([]byte("add 255 1")))
	if result.IsErr() {
		t.Fatal(result.Error())
	}
	program := result.Value().UnwrapOr(ir.Program{})
	ops := lean.FoldList(program.Ops, []ir.Op(nil), func(op ir.Op, ops []ir.Op) []ir.Op {
		return append(ops, op)
	})
	if len(ops) != 2 {
		t.Fatalf("got %d instructions, want 2", len(ops))
	}
	if push, ok := ops[0].Case().(ir.PushU8); !ok || push.Value != 0 {
		t.Fatalf("first instruction = %v, want PushU8(0)", ops[0].Case())
	}
	if _, ok := ops[1].Case().(ir.Halt); !ok {
		t.Fatalf("second instruction = %v, want Halt", ops[1].Case())
	}
}

func TestCompilePreservesConversionDiagnostic(t *testing.T) {
	const source = "add 1 9223372036854775808"
	result := Compile(build.DefaultSettings(), lean.ByteArrayFromBytes([]byte(source)))
	failure := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{}))
	span := failure.Span.UnwrapOr(build.SourceSpan{})
	if !result.IsErr() || failure.Stage != "numbered" || failure.Code != "numbered.range" ||
		!failure.Span.IsSome() || span.Start != 6 || span.End != uint(len(source)) {
		t.Fatalf("got diagnostic %+v, span %+v", failure, span)
	}
}
