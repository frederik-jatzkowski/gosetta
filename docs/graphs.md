# Define a graph IR

A graph IR declares vertex families, directed edge families, and named root
sets. Use a graph when relationships between entities need an explicit
representation, such as dependencies between bindings or successors between
basic blocks.

## Declare the schema

The [MiniCalc](minicalc.md) binding graph uses resolved declaration keys as
vertex identities. A `Reads` edge points from a binding to a binding its
initializer references. The `ResultUses` root set identifies bindings used by
the program's final expression.

~~~go
func Spec() *gosetta.GraphIRSpec {
    f := gosetta.Graphs().IRFactory(build.Types())
    binding := f.Vertex("Binding", f.Field[symbolsmodel.Key]("DefKey"))

    return f.Spec(
        f.Vertices(binding),
        f.Edges(f.Edge("Reads", binding, binding)),
        f.Roots(f.RootSet("ResultUses", binding)),
    )
}
~~~

The second argument to `Vertex` is the required key field. Additional arguments
declare payload fields. A key is a boolean, integer, or string, a named type
based on one, or a struct of such fields. Keys are unique within each vertex family. `Edge`
takes the source family followed by the target family. `RootSet` names the
family whose keys it accepts.

Use separate families when edges connect different kinds of vertices. For
example, a control-flow graph can declare `Successor` from `Block` to `Block`
and `Contains` from `Block` to `Instruction`. An instruction's form can be a
modeled enum payload field. All its variants share the same vertex key and
participate in the same edge families.

## Construct a graph

The generated Go package exposes a record per vertex family, an edge record
per edge family, and a `GraphInput` with lists of vertices, edges, and root
keys. Edge endpoints and roots use their declared families' key types.

~~~go
result := symbolsmodel.Key{ID: 0}
dependency := symbolsmodel.Key{ID: 1}

built := defgraph.NewGraph(defgraph.GraphInput{
    Bindings:   lean.ListFromSlice([]defgraph.Binding{{DefKey: result}, {DefKey: dependency}}),
    Reads:      lean.ListFromSlice([]defgraph.ReadsEdge{{From: result, To: dependency}}),
    ResultUses: lean.ListFromSlice([]symbolsmodel.Key{result}),
})
if built.IsErr() {
    return built
}
graph := built.Value().UnwrapOr(defgraph.Graph{})
neighbors := graph.ReadsFrom(0)
~~~

`NewGraph` rejects duplicate vertex keys within a family and undeclared edge
endpoints or roots. It accepts cycles and repeated edges or roots. The
constructor returns a `lean.Result[Graph, build.Diagnostics]`. It assigns vertex
indices in input order and builds one immutable array of neighbor arrays
per edge family. `ReadsFrom` returns the destination indices for one
binding. It returns an empty row for a binding with no outgoing edges and
`None` for an invalid index. Each row preserves the input order and
repetition of its edges. `Bindings()` returns the vertex array, and
`ResultUses()` returns the indices in the named root set.

A [graph projection](graph-projection.md) builds the input from a tree and calls
`NewGraph` for you. The graph can go directly to a
[graph analysis](graph-analysis.md).

## Generate the graph

Run `go tool gosetta generate ./...`. It writes `graph_gen.go` and the graph types
in `model/types_gen.go`, before the projections and analyses that use them.

## Use the graph in Lean

go-lean translates the graph types. `NewGraph` uses maps and slices, so it is
[opaque](validation.md#use-go-that-go-lean-cannot-model). Lean knows its type and
one assumed law, `resolvesKeys`. If `NewGraph` returns a graph, then:

- the vertices are those of the input, in the same order, with unique keys
- each source vertex has one row per edge family, and all indexes are in bounds
- two vertices are connected exactly if the input has an edge between their keys
- the root indexes stand for the root keys of the input, in the same order

The law doesn't cover the order of edges in a row or how often an edge repeats.
A theorem that depends on the law names it as a condition. MiniCalc's
`reachability/contract.lean` uses it to prove `newGraph_wellFormed`. Gosetta tests
the law on random graphs, but does not prove it.
