package symbols

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax/parser"
)

func TestDefinitions(t *testing.T) {
	parsed := parser.Parse(lean.ByteArrayFromBytes([]byte("let x: int = 10; let y: int = x + 20; y * 2")))
	if parsed.IsErr() {
		t.Fatal(parsed.Error())
	}
	result := Run(parsed.Value().UnwrapOr(syntax.Program{}))
	if result.IsErr() {
		t.Fatal(result.Error())
	}
	table := result.Value().UnwrapOr(symbolsmodel.DefTable{})
	for id, want := range []string{"x", "y"} {
		entry := table.Lookup(symbolsmodel.Key{ID: uint32(id)})
		if !entry.IsSome() || entry.UnwrapOr(symbolsmodel.Binding{}).Name != want {
			t.Errorf("definition %d: want %q, got %v", id, want, entry)
		}
	}
	first := table.Lookup(symbolsmodel.Key{}).UnwrapOr(symbolsmodel.Binding{})
	second := table.Lookup(symbolsmodel.Key{ID: 1}).UnwrapOr(symbolsmodel.Binding{})
	if first.ScopeID != second.ScopeID || first.AvailableFrom <= first.Anchor || first.AvailableFrom >= second.AvailableFrom {
		t.Fatalf("unexpected visibility: %+v, %+v", first, second)
	}
	if table.Lookup(symbolsmodel.Key{ID: 2}).IsSome() {
		t.Fatal("unexpected third declaration")
	}
	old := table.Lookup(symbolsmodel.Key{})
	newTable := table.Insert(symbolsmodel.Key{}, symbolsmodel.Binding{Name: "new"})
	if old.UnwrapOr(symbolsmodel.Binding{}).Name != table.Lookup(symbolsmodel.Key{}).UnwrapOr(symbolsmodel.Binding{}).Name ||
		newTable.Lookup(symbolsmodel.Key{}).UnwrapOr(symbolsmodel.Binding{}).Name != "new" {
		t.Fatal("table insertion did not preserve original value")
	}
}

func TestDuplicateDeclaration(t *testing.T) {
	parsed := parser.Parse(lean.ByteArrayFromBytes([]byte("let x: int = 10; let x: int = 20; x")))
	if parsed.IsErr() {
		t.Fatal(parsed.Error())
	}
	result := Run(parsed.Value().UnwrapOr(syntax.Program{}))
	if failure := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{})); failure.Stage != "symbols" || failure.Code != "definitions.duplicate_name" || failure.Message != `duplicate declaration "x"` ||
		failure.Span.UnwrapOr(build.SourceSpan{}) != (build.SourceSpan{Start: 17, End: 33}) {
		t.Fatalf("duplicate declaration error = %+v", failure)
	}
}
