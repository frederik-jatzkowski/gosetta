package symbols

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax/parser"
	"testing"
)

func TestRecursiveBlocks(t *testing.T) {
	parsed := parser.Parse(lean.ByteArrayFromBytes([]byte("let x: int = 0; ! { int y; let x: int = 1; [ let x: int = 2; ] } | let z: int = 3; z")))
	if parsed.IsErr() {
		t.Fatal(parsed.Error())
	}
	result := Run(parsed.Value().UnwrapOr(syntax.Program{}))
	if result.IsErr() {
		t.Fatal(result.Error())
	}
	table := result.Value().UnwrapOr(DefTable{})
	first := table.Lookup(Key{ID: 0}).UnwrapOr(Binding{})
	inner := table.Lookup(Key{ID: 2}).UnwrapOr(Binding{})
	hoisted := table.Lookup(Key{ID: 1}).UnwrapOr(Binding{})
	isolated := table.Lookup(Key{ID: 3}).UnwrapOr(Binding{})
	last := table.Lookup(Key{ID: 4}).UnwrapOr(Binding{})
	if first.Name != "x" || inner.Name != "x" || hoisted.Name != "y" || isolated.Name != "x" || last.Name != "z" {
		t.Fatal(first, inner, hoisted, isolated, last)
	}
	if !first.After || first.AvailableFrom <= first.Anchor || hoisted.After || hoisted.AvailableFrom != hoisted.Anchor || hoisted.AvailableFrom >= inner.Anchor {
		t.Fatal(first, hoisted)
	}
	if first.ScopeID != last.ScopeID || inner.ScopeID != hoisted.ScopeID || inner.ScopeID == first.ScopeID {
		t.Fatal(first, inner, hoisted, last)
	}
	if p := table.Scopes.Find(inner.ScopeID).UnwrapOr(ScopeInfo{}).Parent; !p.IsSome() || p.UnwrapOr(0) != first.ScopeID {
		t.Fatal(p)
	}
	if isolated.ScopeID == inner.ScopeID || table.Scopes.Find(isolated.ScopeID).UnwrapOr(ScopeInfo{}).Parent.IsSome() {
		t.Fatal(isolated)
	}
}
