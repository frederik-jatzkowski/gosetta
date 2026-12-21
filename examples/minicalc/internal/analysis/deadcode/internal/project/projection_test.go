package project_test

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"slices"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
)

func TestProjection(t *testing.T) {
	x, y, z := key(0), key(1), key(2)
	refs := optir.MakeTimes(optir.MakePlus(optir.MakeReference(x), optir.MakeReference(y)), optir.MakeReference(x))
	tree := program(optir.MakeReference(z), optir.MakeLet(x, optir.MakeLiteral(1)),
		optir.MakeLet(y, optir.MakeReference(x)), optir.MakeLet(z, refs))
	result := project.Run(tree)
	if result.IsErr() {
		t.Fatal(result.Error().UnwrapOr(build.Diagnostics{}))
	}
	graph := result.Value().UnwrapOr(defgraph.Graph{})
	if got := arrayValues(graph.Bindings()); !slices.Equal(got, []defgraph.Binding{{DefKey: x}, {DefKey: y}, {DefKey: z}}) {
		t.Fatalf("bindings = %v", got)
	}
	for i, want := range [][]defgraph.BindingIndex{{}, {0}, {0, 1, 0}} {
		row := graph.ReadsFrom(defgraph.BindingIndex(i))
		if !row.IsSome() || !slices.Equal(arrayValues(row.UnwrapOr(lean.Array[defgraph.BindingIndex]{})), want) {
			t.Fatalf("neighbors of %d = %v, want %v", i, row, want)
		}
	}
	if graph.ReadsFrom(3).IsSome() || !slices.Equal(arrayValues(graph.ResultUses()), []defgraph.BindingIndex{2}) {
		t.Fatal("incorrect roots or bounds check")
	}
}

func TestProjectionLinking(t *testing.T) {
	x, y := key(0), key(1)
	literal := optir.MakeLiteral(1)
	for _, test := range []struct {
		name string
		tree optir.Program
		err  string
	}{
		{"constant", program(literal), ""},
		{"forward edge", program(literal, optir.MakeLet(x, optir.MakeReference(y)), optir.MakeLet(y, literal)), ""},
		{"unknown endpoint", program(literal, optir.MakeLet(x, optir.MakeReference(y))), "Reads target key"},
		{"unknown root", program(optir.MakeReference(x)), "ResultUses root key"},
		{"duplicate binding", program(literal, optir.MakeLet(x, literal), optir.MakeLet(x, literal)), "duplicate Binding key"},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := project.Run(test.tree)
			if test.err != "" {
				if failure := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{})); !strings.Contains(failure.Message, test.err) {
					t.Fatalf("got %v, want error containing %q", failure, test.err)
				}
				return
			}
			if result.IsErr() {
				t.Fatal(result.Error().UnwrapOr(build.Diagnostics{}))
			}
			graph := result.Value().UnwrapOr(defgraph.Graph{})
			if test.name == "constant" && graph.Bindings().Size()+graph.ResultUses().Size() != 0 {
				t.Fatal("constant expression produced graph entries")
			}
			if test.name == "forward edge" && !slices.Equal(arrayValues(graph.ReadsFrom(0).UnwrapOr(lean.Array[defgraph.BindingIndex]{})), []defgraph.BindingIndex{1}) {
				t.Fatal("forward edge was not resolved")
			}
		})
	}
}

func key(id uint32) symbolsmodel.Key { return symbolsmodel.Key{ID: id} }

func program(final optir.Expr, stmts ...optir.Stmt) optir.Program {
	var list lean.List[optir.Stmt]
	for i := len(stmts) - 1; i >= 0; i-- {
		list = lean.Cons(stmts[i], list)
	}
	return optir.MakeProgram(list, final)
}

func arrayValues[T any](items lean.Array[T]) []T {
	var zero T
	result := make([]T, 0, items.Size())
	for i := uint(0); i < items.Size(); i++ {
		result = append(result, items.Get(i).UnwrapOr(zero))
	}
	return result
}
