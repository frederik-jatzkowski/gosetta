package symbols

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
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
	table := result.Value().UnwrapOr(symbolsmodel.DefTable{})
	first := table.Lookup(symbolsmodel.Key{ID: 0}).UnwrapOr(symbolsmodel.Binding{})
	inner := table.Lookup(symbolsmodel.Key{ID: 2}).UnwrapOr(symbolsmodel.Binding{})
	hoisted := table.Lookup(symbolsmodel.Key{ID: 1}).UnwrapOr(symbolsmodel.Binding{})
	isolated := table.Lookup(symbolsmodel.Key{ID: 3}).UnwrapOr(symbolsmodel.Binding{})
	last := table.Lookup(symbolsmodel.Key{ID: 4}).UnwrapOr(symbolsmodel.Binding{})
	if first.Name != "x" || inner.Name != "x" || hoisted.Name != "y" || isolated.Name != "x" || last.Name != "z" {
		t.Fatal(first, inner, hoisted, isolated, last)
	}
	if !first.After || first.AvailableFrom <= first.Anchor || hoisted.After || hoisted.AvailableFrom != hoisted.Anchor || hoisted.AvailableFrom >= inner.Anchor {
		t.Fatal(first, hoisted)
	}
	if first.ScopeID != last.ScopeID || inner.ScopeID != hoisted.ScopeID || inner.ScopeID == first.ScopeID {
		t.Fatal(first, inner, hoisted, last)
	}
	if p := table.Scopes.Find(inner.ScopeID).UnwrapOr(symbolsmodel.ScopeInfo{}).Parent; !p.IsSome() || p.UnwrapOr(0) != first.ScopeID {
		t.Fatal(p)
	}
	if isolated.ScopeID == inner.ScopeID || table.Scopes.Find(isolated.ScopeID).UnwrapOr(symbolsmodel.ScopeInfo{}).Parent.IsSome() {
		t.Fatal(isolated)
	}
	if got := table.ResolveAt("variables", "x", first.Anchor); got.IsSome() {
		t.Fatal("initializer sees its own declaration", got)
	}
	if got := table.ResolveAt("variables", "x", inner.Anchor); got.IsSome() {
		t.Fatal("outer declaration anchor still encloses the nested block", got)
	}
	if got := table.ResolveAt("variables", "y", hoisted.Anchor); !got.IsSome() || got.UnwrapOr(symbolsmodel.Key{}).ID != 1 {
		t.Fatal("hoisted binding unavailable on entry", got)
	}
	if got := table.ResolveAt("variables", "y", isolated.Anchor); got.IsSome() {
		t.Fatal("independent frame sees outer binding", got)
	}
}

func TestRecursiveBlocksFallBackToVisibleOuterBinding(t *testing.T) {
	parsed := parser.Parse(lean.ByteArrayFromBytes([]byte("! let x: int = 0; | { int y; let x: int = 1; } x")))
	if parsed.IsErr() {
		t.Fatal(parsed.Error())
	}
	result := Run(parsed.Value().UnwrapOr(syntax.Program{}))
	if result.IsErr() {
		t.Fatal(result.Error())
	}
	table := result.Value().UnwrapOr(symbolsmodel.DefTable{})
	inner := table.Lookup(symbolsmodel.Key{ID: 2}).UnwrapOr(symbolsmodel.Binding{})
	if got := table.ResolveAt("variables", "x", inner.Anchor); got != lean.Some(symbolsmodel.Key{ID: 0}) {
		t.Fatal("unavailable inner binding should leave the outer binding visible", got)
	}
}
