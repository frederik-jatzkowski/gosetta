package irchain_test

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/checked/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/fromsource/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/mapped/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/spliced/model"
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/checked"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/fromsource"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/mapped"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/spliced"
)

func must[T, E any](t *testing.T, result lean.Result[T, E]) T {
	t.Helper()
	var value T
	var failure E
	if !result.IsOk() {
		t.Fatal(result.Error().UnwrapOr(failure))
	}
	return result.Value().UnwrapOr(value)
}

func parse(t *testing.T, input string) first.Program {
	t.Helper()
	return must(t, fromsource.Run(must(t, parser.Parse(lean.ByteArrayFromBytes([]byte(input)))), fromsourcemodel.Context{}))
}

func annotate(t *testing.T, input string) annotatedmodel.Program {
	t.Helper()
	program := parse(t, input)
	return must(t, annotated.Run(program, must(t, bindings.Run(program))))
}

func entries(values ...second.Entry) lean.List[second.Entry] {
	var result lean.List[second.Entry]
	for i := len(values) - 1; i >= 0; i-- {
		result = lean.Cons(values[i], result)
	}
	return result
}

func TestChainedIR(t *testing.T) {
	program := must(t, checked.Run(annotate(t, "let a: int = 1; let b: int = 2; a + b")))
	if program.Key.ID != 1 {
		t.Fatalf("root helper read key %d, want the last reference's key 1", program.Key.ID)
	}
	got := must(t, mapped.Run(program, mappedmodel.Context{Base: 10}))
	want := second.MakeProgram(entries(
		second.MakeEntry("a", 11), second.MakeEntry("b", 12),
		second.MakeEntry("a", 11), second.MakeEntry("b", 12),
	))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mapped: got %+v, want %+v", got, want)
	}
	got = must(t, spliced.Run(program, splicedmodel.Context{}))
	want = second.MakeProgram(entries(
		second.MakeEntry("a", 0), second.MakeEntry("b", 1),
		second.MakeEntry("a", 0), second.MakeEntry("a", 0),
		second.MakeEntry("b", 1), second.MakeEntry("b", 1),
	))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("spliced: got %+v, want %+v", got, want)
	}
	empty := annotate(t, "1")
	if !reflect.DeepEqual(must(t, mapped.Run(empty, mappedmodel.Context{})), second.Program{}) ||
		!reflect.DeepEqual(must(t, spliced.Run(empty, splicedmodel.Context{})), second.Program{}) {
		t.Fatal("empty list should stay empty")
	}
	if failure := mapped.Run(empty, mappedmodel.Context{Reject: true}).Error().UnwrapOr(mappedmodel.CompileError{}); failure.Message != "context rejected" {
		t.Fatalf("empty list should still evaluate its context helper: %+v", failure)
	}
}

func TestChainedIRFailures(t *testing.T) {
	duplicate := parse(t, "let a: int = 1; let a: int = 2; a")
	if failure := bindings.Run(duplicate).Error().UnwrapOr(bindingsmodel.CompileError{}); failure.Message != "duplicate declaration" {
		t.Fatal(failure)
	}
	unresolved := parse(t, "missing")
	table := must(t, bindings.Run(unresolved))
	if failure := annotated.Run(unresolved, table).Error().UnwrapOr(annotatedmodel.CompileError{}); failure.Message != "missing reference" {
		t.Fatal(failure)
	}
	invalid := annotate(t, "let invalid: int = 0; invalid")
	if failure := checked.Run(invalid).Error().UnwrapOr(checkedmodel.CompileError{}); failure.Message != "invalid" {
		t.Fatal(failure)
	}
	program := annotate(t, "let fail: int = 0; fail")
	if failure := mapped.Run(program, mappedmodel.Context{Reject: true}).Error().UnwrapOr(mappedmodel.CompileError{}); failure.Message != "context rejected" {
		t.Fatal(failure)
	}
	if failure := mapped.Run(program, mappedmodel.Context{}).Error().UnwrapOr(mappedmodel.CompileError{}); failure.Message != "reference rejected" {
		t.Fatal(failure)
	}
}
