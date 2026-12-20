# Project a tree into a graph

A graph projection collects graph entries from a tree that already has the
keys the graph needs. Gosetta walks the tree, calls your collectors for the
matching variants, and assembles the result using the
[graph schema](graphs.md).

## Register collectors

MiniCalc projects its structured optimization IR into a binding dependency graph. Each
binding has a resolved `DefKey` from the front end.

~~~go
func Spec() *gosetta.GraphProjectionSpec {
    f := gosetta.NewGraphProjectionPassFactory(
        optir.Spec(), defgraph.Spec(), defgraph.Stage().Name,
    )
    return f.Pass(
        f.VerticesFrom("Binding", projectmodel.Bindings),
        f.EdgesFrom("Reads", projectmodel.InitializerReads),
        f.RootsFrom("ResultUses", projectmodel.FinalUses),
    )
}
~~~

Each named collector takes a source variant and returns a modeled list. The
rule names the graph family that receives its entries.

~~~go
func Bindings(binding optir.Let) lean.List[defgraphmodel.Binding]
func InitializerReads(binding optir.Let) lean.List[defgraphmodel.ReadsEdge]
func FinalUses(program optir.Program) lean.List[symbolsmodel.Key]
~~~

`Bindings` emits one vertex per declaration. `InitializerReads` emits an
edge from that declaration to each key referenced in its initializer.
`FinalUses` emits roots for keys referenced by the final expression. An edge
record holds the declared key types in its `From` and `To` fields.

The driver visits children in schema order and runs matching collectors
after visiting the children. Multiple rules for a variant run in declaration
order. The graph constructor validates the complete input, so collectors
can refer to keys whose vertices are emitted later in the walk. Duplicate
vertex keys, unknown edge endpoints, and unknown roots produce errors.

## Compute reusable facts upstream

MiniCalc's collectors walk the initializer or final expression to find
references. These subtrees are disjoint. If several passes need the
references, an [attribute pass](attributes.md) can compute them once and
attach them to the tree consumed by projection.

A control-flow projection can read destinations resolved by an earlier
pass. In this example, the source variant already identifies the block
containing the branch and its destination:

~~~go
//golean:export
func Successors(branch ready.Branch) lean.List[cfgmodel.SuccessorEdge] {
    edge := cfgmodel.SuccessorEdge{From: branch.Block, To: branch.Destination}
    return lean.Cons(edge, lean.List[cfgmodel.SuccessorEdge]{})
}
~~~

Register that helper with `f.EdgesFrom("Successor", Successors)`. A source
pass that resolves enclosing loop targets needs the appropriate traversal.
If it also introduces synthetic blocks, consider a
[lowering pass](lowering.md) to a tree with explicit block keys and
destinations before projecting the graph.

## Generate Go and Lean

Give the projection stage direct Composer dependencies on the source tree
and target graph stages. The graph schema generates the modeled vertex and
edge records used in collector signatures. Keep collectors in the
projection stage's `model` package and export them to go-lean.

Run the MiniCalc generators and model checks from the module root:

~~~console
go run -tags=gosetta ./examples/minicalc/tools/irgen
go run -tags=gosetta ./examples/minicalc/tools/graphgen
go run -tags=gosetta ./examples/minicalc/tools/projectiongen
go tool go-lean transpile ./examples/minicalc/internal/optir
go tool go-lean transpile ./examples/minicalc/internal/structured/model
go tool go-lean transpile ./examples/minicalc/internal/analysis/deadcode/...
lake build
~~~

The projection emits `pass_gen.go`, whose `Run` returns a
`lean.Result[Graph, GraphError]`, and `pass_gen.lean`, which uses the translated
collectors to define collection and linking. The generated
`project_wellFormed` theorem proves that a successful Lean projection
satisfies the graph schema's `WellFormed` predicate.
