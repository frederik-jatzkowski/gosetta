//golean:verify:import examples.minicalc.internal.analysis.deadcode.internal.reachability.contract
package check

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	defgraphmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/algorithm"
	reachabilitymodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
)

// RootFacts is a fully modeled analysis for a graph whose roots are unique.
//
//golean:verify emptyRootFacts : RootFacts (GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph/model».EmptyGraph) = []
func RootFacts(graph defgraphmodel.Graph) lean.List[reachabilitymodel.Entry] {
	roots := graph.ResultUses()
	state := rootState{Roots: roots, Bindings: graph.Bindings(), Entries: lean.List[reachabilitymodel.Entry]{}}
	return lean.FoldN(roots.Size(), state, addRoot).Entries
}

type rootState struct {
	Roots    lean.Array[defgraphmodel.BindingIndex]
	Bindings lean.Array[defgraphmodel.Binding]
	Entries  lean.List[reachabilitymodel.Entry]
}

func addRoot(i uint, state rootState) rootState {
	root := state.Roots.Get(i)
	if root.IsSome() {
		binding := state.Bindings.Get(uint(root.UnwrapOr(0)))
		if binding.IsSome() {
			key := binding.UnwrapOr(defgraphmodel.Binding{DefKey: symbolsmodel.Key{ID: 0}}).DefKey
			entry := reachabilitymodel.Entry{Key: key, Fact: true}
			return rootState{Roots: state.Roots, Bindings: state.Bindings, Entries: lean.Cons(entry, state.Entries)}
		}
	}
	return state
}

//golean:verify assumedFacts : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/algorithm».Assumptions.reachableFacts →
//golean:verify+   ∀ graph, MiniCalcReachability.Correct graph (ReachabilityFacts graph)
func ReachabilityFacts(graph defgraphmodel.Graph) lean.List[reachabilitymodel.Entry] {
	return algorithm.Compute(graph)
}
