package compiler_test

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/vm"
)

func TestMiniCalcPipeline(t *testing.T) {
	source := []byte("let x: int = 10; let y: int = x + 20; y * 2")
	compiled := compiler.Compile(build.DefaultSettings(), lean.ByteArrayFromBytes(source))
	if compiled.IsErr() {
		t.Fatal(compiled.Error().UnwrapOr(build.Diagnostics{}))
	}
	program := compiled.Value().UnwrapOr(ir.Program{})
	actual := lean.FoldList(program.Ops, []ir.Op(nil), func(op ir.Op, ops []ir.Op) []ir.Op {
		return append(ops, op)
	})
	want := []ir.Op{
		ir.MakePush(10), ir.MakeStore(0),
		ir.MakeLoad(0), ir.MakePush(20), ir.MakeAdd(), ir.MakeStore(1),
		ir.MakeLoad(1), ir.MakePush(2), ir.MakeMul(), ir.MakeHalt(),
	}
	if !reflect.DeepEqual(actual, want) {
		t.Fatalf("operations = %v, want %v", actual, want)
	}
	result := vm.Run(program)
	if result.IsErr() || result.Value().UnwrapOr(0) != 60 {
		t.Fatalf("execution = %v, want 60", result)
	}
}

func TestCompilePreservesResolveError(t *testing.T) {
	result := compiler.Compile(build.DefaultSettings(), lean.ByteArrayFromBytes([]byte("let x: int = x; x")))
	if err := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{})); err.Stage != "resolved" {
		t.Fatalf("got %v, want a resolve error", err)
	}
}

func TestGroupingWithEmptyStatements(t *testing.T) {
	result := compiler.Compile(build.DefaultSettings(), lean.ByteArrayFromBytes([]byte("(1 + 2) * 3")))
	if result.IsErr() {
		t.Fatal(result.Error().UnwrapOr(build.Diagnostics{}))
	}
	executed := vm.Run(result.Value().UnwrapOr(ir.Program{}))
	if executed.IsErr() || executed.Value().UnwrapOr(0) != 9 {
		t.Fatalf("execution = %v, want 9", executed)
	}
}

func TestCompileEliminatesDeadBindings(t *testing.T) {
	source := lean.ByteArrayFromBytes([]byte("let spare: int = 99; let seed: int = 2; let unused: int = spare * 7; let answer: int = seed + 3; answer"))
	compiled := compiler.Compile(build.DefaultSettings(), source)
	if compiled.IsErr() {
		t.Fatal(compiled.Error().UnwrapOr(build.Diagnostics{}))
	}
	program := compiled.Value().UnwrapOr(ir.Program{})
	actual := lean.FoldList(program.Ops, []ir.Op(nil), func(op ir.Op, ops []ir.Op) []ir.Op {
		return append(ops, op)
	})
	want := []ir.Op{
		ir.MakePush(2), ir.MakeStore(1), ir.MakeLoad(1), ir.MakePush(3),
		ir.MakeAdd(), ir.MakeStore(3), ir.MakeLoad(3), ir.MakeHalt(),
	}
	if !reflect.DeepEqual(actual, want) {
		t.Fatalf("operations = %v, want %v", actual, want)
	}
	if result := vm.Run(program); result.IsErr() || result.Value().UnwrapOr(0) != 5 {
		t.Fatalf("execution = %v, want 5", result)
	}
	unoptimized := compiler.Compile(build.Settings{OptimizationLevel: 1}, source)
	if unoptimized.IsErr() {
		t.Fatal(unoptimized.Error().UnwrapOr(build.Diagnostics{}))
	}
	if result := vm.Run(unoptimized.Value().UnwrapOr(ir.Program{})); result.IsErr() || result.Value().UnwrapOr(0) != 5 {
		t.Fatalf("execution with optimization disabled = %v, want 5", result)
	}
}

func TestCompileValidatesDeadInitializer(t *testing.T) {
	compiled := compiler.Compile(build.DefaultSettings(), lean.ByteArrayFromBytes([]byte("let unused: int = missing; 5")))
	if failure := diagnosticstest.First(compiled.Error().UnwrapOr(build.Diagnostics{})); failure.Stage != "resolved" {
		t.Fatalf("got %v, want unresolved initializer diagnostic", failure)
	}
}

func TestTypeInferencePreservesMissingIndexDiagnostic(t *testing.T) {
	program := declaredmodel.NewProgramProgramNode(declaredmodel.ProgramNode{
		Final: declaredmodel.NewExprVarExpr(declaredmodel.VarExpr{Name: "x"}),
	})
	result := inferred.Run(program, declaredmodel.AttributeIndex{})
	diagnostic := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{}))
	if diagnostic.Stage != "inferred" || diagnostic.Code != "attribute" || diagnostic.Message != "missing index" || diagnostic.Span.IsSome() {
		t.Fatalf("unexpected missing-index diagnostic: %v", diagnostic)
	}
}
