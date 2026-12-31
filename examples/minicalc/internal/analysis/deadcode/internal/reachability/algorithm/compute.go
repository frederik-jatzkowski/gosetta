//golean:verify:import examples.minicalc.internal.analysis.deadcode.internal.reachability.contract
package algorithm

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	defgraph "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/model"
)

// Compute visits each reachable binding at most once and reports every binding.
//
//golean:opaque
//golean:assume reachableFacts : ∀ graph,
//golean:assume+   MiniCalcReachability.Correct graph (Compute graph)
func Compute(graph defgraph.Graph) lean.List[reachabilitymodel.Entry] {
	bindings := graph.Bindings()
	seen := make([]bool, bindings.Size())
	pending := make([]defgraph.BindingIndex, 0)
	enqueue := func(index defgraph.BindingIndex) {
		if uint(index) < uint(len(seen)) && !seen[index] {
			seen[index] = true
			pending = append(pending, index)
		}
	}
	roots := graph.ResultUses()
	for i := uint(0); i < roots.Size(); i++ {
		enqueue(roots.Get(i).UnwrapOr(0))
	}
	for i := 0; i < len(pending); i++ {
		row := graph.ReadsFrom(pending[i]).UnwrapOr(lean.Array[defgraph.BindingIndex]{})
		for j := uint(0); j < row.Size(); j++ {
			enqueue(row.Get(j).UnwrapOr(0))
		}
	}
	var entries lean.List[reachabilitymodel.Entry]
	for i := bindings.Size(); i > 0; i-- {
		binding := bindings.Get(i - 1).UnwrapOr(defgraph.Binding{})
		entries = lean.Cons(reachabilitymodel.Entry{Key: binding.DefKey, Fact: seen[i-1]}, entries)
	}
	return entries
}
