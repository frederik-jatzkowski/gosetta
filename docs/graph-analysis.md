# Analyze a graph

A graph analysis takes the modeled graph produced by a
[projection](graph-projection.md) and publishes keyed facts. Gosetta calls
one named algorithm and builds a typed index from the entries it returns.

## Register an algorithm

MiniCalc computes which bindings its final expression can reach. Its
algorithm returns one entry per binding, keyed by the declaration's
resolved key.

~~~go
type Entry struct {
    Key  symbolsmodel.Key
    Fact bool
}

func Spec() *gosetta.GraphAnalysisSpec {
    f := gosetta.NewGraphAnalysisPassFactory(
        defgraph.Spec(), defgraph.Stage().Name,
    )
    return f.Pass(algorithm.Compute)
}
~~~

Declare `Entry` in the analysis stage's `model` package. Here `Compute`
takes `defgraph.Graph` and returns `lean.List[reachabilitymodel.Entry]`.
It seeds its worklist with `graph.ResultUses()` and follows
`graph.ReadsFrom(index)`. The algorithm gets each original declaration key
from `graph.Bindings()`.

The generated `Run` returns `lean.Result[Index, AnalysisError]`. It rejects
duplicate keys. `Lookup` returns `Some(false)` for a known dead binding and
`None` for a key without a fact.

## Consume the index

MiniCalc passes the reachability index to a bottom-up transform:

~~~go
f := gosetta.NewTransformPassFactory(optir.Spec())
live := f.Index(reachability.Spec(), reachability.Stage().Name)
return f.Pass(
    f.Driver(f.BottomUp()),
    f.Rules(f.FromIndex(live, deadletmodel.ReplaceDeadLet)),
)
~~~

The rewrite checks a binding's fact. A known dead binding becomes a
`Noop` in the structured IR, while a missing fact keeps the binding.
Stack lowering emits an empty instruction sequence for `Noop`. See the
[MiniCalc walkthrough](minicalc.md) for the resulting instructions.

## Reason about the result in Lean

A go-lean-modeled algorithm can export `Compute` and prove laws about
its entries. An ordinary Go algorithm with a modeled signature can put a
`//golean:assume` contract directly on `Compute`. A verified caller can
abstract that operation and use the contract as a premise.

MiniCalc uses an ordinary Go worklist. Its Lean contract states that each
binding has a fact and that the live facts are exactly those reachable from
the graph roots. The generated index specification relates lookup results
to the callback's entries. The contract is an assumption about the runtime
worklist.
