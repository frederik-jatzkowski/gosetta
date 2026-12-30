package irchain_test

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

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
	return must(t, fromsource.Run(must(t, parser.Parse(lean.ByteArrayFromBytes([]byte(input))))))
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
	got := must(t, mapped.Run(program))
	want := second.MakeProgram(entries(
		second.MakeEntry("a", 11), second.MakeEntry("b", 12),
		second.MakeEntry("a", 11), second.MakeEntry("b", 12),
	))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mapped: got %+v, want %+v", got, want)
	}
	got = must(t, spliced.Run(program))
	want = second.MakeProgram(entries(
		second.MakeEntry("a", 0), second.MakeEntry("b", 1),
		second.MakeEntry("a", 0), second.MakeEntry("a", 0),
		second.MakeEntry("b", 1), second.MakeEntry("b", 1),
	))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("spliced: got %+v, want %+v", got, want)
	}
	empty := annotate(t, "1")
	if !reflect.DeepEqual(must(t, mapped.Run(empty)), second.Program{}) ||
		!reflect.DeepEqual(must(t, spliced.Run(empty)), second.Program{}) {
		t.Fatal("empty list should stay empty")
	}
	rejectEmpty := empty
	rejectEmpty.Key.ID = 999
	if failure := diagnosticstest.First(mapped.Run(rejectEmpty).Error().UnwrapOr(build.Diagnostics{})); failure.Message != "context rejected" {
		t.Fatalf("empty list should still evaluate its context helper: %+v", failure)
	}
}

func TestIRSpansReachLaterPasses(t *testing.T) {
	const source = "let a: int = 1; 2 * a"
	program := annotate(t, source)
	spans := lean.FoldList(program.Entries, []string(nil), func(entry annotatedmodel.Entry, spans []string) []string {
		if node, ok := entry.Case().(annotatedmodel.Reference); ok {
			span := node.Span.UnwrapOr(build.SourceSpan{})
			return append(spans, source[span.Start:span.End])
		}
		return spans
	})
	if !reflect.DeepEqual(spans, []string{"a"}) {
		t.Fatalf("reference spans cover %q, want the reference to a", spans)
	}
}

func TestChainedIRFailures(t *testing.T) {
	duplicate := parse(t, "let a: int = 1; let a: int = 2; a")
	if failure := diagnosticstest.First(bindings.Run(duplicate).Error().UnwrapOr(build.Diagnostics{})); failure.Code != "definitions.duplicate_name" ||
		failure.Message != `duplicate declaration "a"` || failure.Span.IsSome() {
		t.Fatal(failure)
	}
	unresolved := parse(t, "1+missing")
	table := must(t, bindings.Run(unresolved))
	if failure := diagnosticstest.First(annotated.Run(unresolved, table).Error().UnwrapOr(build.Diagnostics{})); failure.Code != "attribute.unresolved_name" || failure.Message != `unresolved name "missing"` ||
		failure.Span.UnwrapOr(build.SourceSpan{}) != (build.SourceSpan{Start: 2, End: 9}) {
		t.Fatal(failure)
	}
	invalid := annotate(t, "let invalid: int = 0; invalid")
	if failure := diagnosticstest.First(checked.Run(invalid).Error().UnwrapOr(build.Diagnostics{})); failure.Message != "invalid" {
		t.Fatal(failure)
	}
	program := annotate(t, "let fail: int = 0; fail")
	rejectProgram := program
	rejectProgram.Key.ID = 999
	if failure := diagnosticstest.First(mapped.Run(rejectProgram).Error().UnwrapOr(build.Diagnostics{})); failure.Message != "context rejected" {
		t.Fatal(failure)
	}
	if failure := diagnosticstest.First(mapped.Run(program).Error().UnwrapOr(build.Diagnostics{})); failure.Message != "reference rejected" {
		t.Fatal(failure)
	}
}
