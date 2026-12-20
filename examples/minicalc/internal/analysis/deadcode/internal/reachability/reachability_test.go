package reachability

import (
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
)

func TestReachabilityIncludesCycleAndReportsDeadBinding(t *testing.T) {
	a, b, dead := symbolsmodel.Key{ID: 10}, symbolsmodel.Key{ID: 2}, symbolsmodel.Key{ID: 10_000}
	built := defgraph.NewGraph(defgraph.GraphInput{
		Bindings:   []defgraph.Binding{{DefKey: a}, {DefKey: dead}, {DefKey: b}},
		Reads:      []defgraph.ReadsEdge{{From: a, To: b}, {From: b, To: a}},
		ResultUses: []symbolsmodel.Key{a},
	})
	if built.IsErr() {
		t.Fatal(built.Error().UnwrapOr(defgraph.GraphError{}))
	}
	result := Run(built.Value().UnwrapOr(defgraph.Graph{}))
	if result.IsErr() {
		t.Fatal(result.Error().UnwrapOr(AnalysisError{}))
	}
	index := result.Value().UnwrapOr(Index{})
	if !index.Lookup(a).UnwrapOr(false) || !index.Lookup(b).UnwrapOr(false) ||
		index.Lookup(dead).UnwrapOr(true) || index.Lookup(symbolsmodel.Key{ID: 3}).IsSome() {
		t.Fatal("incorrect reachability facts")
	}
}

func TestIndexRejectsDuplicateFacts(t *testing.T) {
	entry := reachabilitymodel.Entry{Key: symbolsmodel.Key{ID: 7}, Fact: true}
	result := indexEntries(lean.Cons(entry, lean.Cons(entry, lean.List[reachabilitymodel.Entry]{})))
	if err := result.Error().UnwrapOr(AnalysisError{}); !strings.Contains(err.Message, "duplicate fact key") {
		t.Fatalf("got %v, want duplicate fact key", err)
	}
}
