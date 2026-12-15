package symbols

import (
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
	table := result.Value().UnwrapOr(DefTable{})
	for id, want := range []string{"x", "y"} {
		entry := table.Lookup(Key{ID: uint32(id)})
		if !entry.IsSome() || entry.UnwrapOr(Binding{}).Name != want {
			t.Errorf("definition %d: want %q, got %v", id, want, entry)
		}
	}
	first := table.Lookup(Key{}).UnwrapOr(Binding{})
	second := table.Lookup(Key{ID: 1}).UnwrapOr(Binding{})
	if first.ScopeID != second.ScopeID || first.AvailableFrom <= first.Anchor || first.AvailableFrom >= second.AvailableFrom {
		t.Fatalf("unexpected visibility: %+v, %+v", first, second)
	}
	if table.Lookup(Key{ID: 2}).IsSome() {
		t.Fatal("unexpected third declaration")
	}
	old := table.Lookup(Key{})
	newTable := table.Insert(Key{}, Binding{Name: "new"})
	if old.UnwrapOr(Binding{}).Name != table.Lookup(Key{}).UnwrapOr(Binding{}).Name ||
		newTable.Lookup(Key{}).UnwrapOr(Binding{}).Name != "new" {
		t.Fatal("table insertion did not preserve original value")
	}
}

func TestDuplicateDeclaration(t *testing.T) {
	parsed := parser.Parse(lean.ByteArrayFromBytes([]byte("let x: int = 10; let x: int = 20; x")))
	if parsed.IsErr() {
		t.Fatal(parsed.Error())
	}
	result := Run(parsed.Value().UnwrapOr(syntax.Program{}))
	if failure := result.Error().UnwrapOr(syntax.CompileError{}); failure.Stage != "symbols" || failure.Message != "duplicate declaration" {
		t.Fatalf("duplicate declaration error = %+v", failure)
	}
}
