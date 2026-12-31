# Project a tree into a graph

A graph projection builds a [graph](graphs.md) from a tree that already has the
keys the graph needs. You write one function that returns all vertices, edges,
and roots. Gosetta passes them to `NewGraph` and connects the stages.

## Write the projection

MiniCalc projects its optimization IR into a graph of dependencies between
bindings:

~~~go
func Spec() *gosetta.GraphProjectionSpec {
    return gosetta.Graphs().ProjectionFactory(optir.Spec(), defgraph.Spec()).Pass(projectmodel.Project)
}
~~~

The function takes the root of the tree and returns the `GraphInput` of the graph:

~~~go
//golean:export
func Project(program optir.Program) defgraphmodel.GraphInput {
    reversed := lean.FoldList(program.Statements, lean.List[optir.Stmt]{}, prependStatement)
    return lean.FoldList(reversed, defgraphmodel.GraphInput{
        Bindings:   lean.List[defgraphmodel.Binding]{},
        Reads:      lean.List[defgraphmodel.ReadsEdge]{},
        ResultUses: references(program.Final, lean.List[symbolsmodel.Key]{}),
    }, addStatement)
}
~~~

`addStatement` adds a vertex for each `Let`, and an edge to each binding that its
initializer reads. `references` collects the keys that an expression uses.

The order of the entries doesn't matter for linking: an edge can refer to a vertex
that comes later. Duplicate vertex keys, unknown edge endpoints, and unknown roots
are errors.

## Use ordinary Go

The function can also be any Go code, with loops, slices, and maps. If you use
Lean, mark it with `//golean:opaque`. Lean then knows its type and the laws you
state, but not its body.

~~~go
//golean:opaque
func Project(program ssa.Program) graphmodel.GraphInput {
    var blocks []graphmodel.Block
    var successors []graphmodel.SuccessorEdge
    // Fill the slices.
    return graphmodel.GraphInput{
        Blocks:    lean.ListFromSlice(blocks),
        Successor: lean.ListFromSlice(successors),
        Entry:     lean.ListFromSlice([]uint64{0}),
    }
}
~~~

Without Lean, you need neither directive. See
[Work without verification first](generation.md#work-without-verification-first).

## Prepare the tree first

If several passes need the same facts, such as the references in an expression,
compute them once in an [attribute pass](attributes.md) and read them from the
tree. If the graph needs blocks that the tree doesn't have, consider a
[lowering pass](lowering.md) to a tree with explicit block keys first.

## Generated code

`pass_gen.go` contains `Run`, which returns a `lean.Result[Graph, build.Diagnostics]`:

~~~go
func Run(program optir.Program) lean.Result[defgraphmodel.Graph, build.Diagnostics] {
    return defgraph.NewGraph(projectmodel.Project(program))
}
~~~

go-lean translates `Run` as it is. Lean knows `NewGraph` by its
[assumed law](graphs.md#use-the-graph-in-lean).
