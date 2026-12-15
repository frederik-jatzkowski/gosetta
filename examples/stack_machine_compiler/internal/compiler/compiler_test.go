package compiler

import (
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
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
			compiled := Compile(lean.ByteArrayFromBytes([]byte(test.source)))
			if compiled.IsErr() {
				t.Fatalf("compile: %+v", compiled.Error().UnwrapOr(syntax.CompileError{}))
			}
			executed := vm.Run(compiled.Value().UnwrapOr(ir.Program{}))
			if executed.IsErr() || executed.Value().UnwrapOr(vm.Value{}) != test.want {
				t.Fatalf("run: value %+v, error %+v, want %+v", executed.Value().UnwrapOr(vm.Value{}), executed.Error().UnwrapOr(syntax.CompileError{}), test.want)
			}
		})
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
		{"999999999999999999999999999", "lex", ""},
		{"256", "typed", "integer literal must be between 0 and 255"},
		{"add true 1", "typed", "arithmetic operands must be U8"},
		{"eq false true", "typed", "comparison operands must be U8"},
		{"not 0", "typed", "not operand must be Bool"},
		{"and false 0", "typed", "and operands must be Bool"},
		{"and not 1 add false 1", "typed", "not operand must be Bool"},
	} {
		t.Run(test.source, func(t *testing.T) {
			result := Compile(lean.ByteArrayFromBytes([]byte(test.source)))
			err := result.Error().UnwrapOr(syntax.CompileError{})
			if !result.IsErr() || err.Stage != test.stage || (test.message != "" && err.Message != test.message) {
				t.Fatalf("got %+v, want stage %q and message %q", err, test.stage, test.message)
			}
		})
	}
}
