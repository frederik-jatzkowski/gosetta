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
    f := gosetta.NewGraphIRFactory()
    binding := f.Vertex("Binding", f.Field[symbolsmodel.Key]("DefKey"))

    return f.Spec(
        f.Vertices(binding),
        f.Edges(f.Edge("Reads", binding, binding)),
        f.Roots(f.RootSet("ResultUses", binding)),
    )
}
~~~

The second argument to `Vertex` is the required key field. Additional arguments
declare payload fields. Keys are unique within each vertex family. `Edge`
takes the source family followed by the target family. `RootSet` names the
family whose keys it accepts.

Use separate families when edges connect different kinds of vertices. For
example, a control-flow graph can declare `Successor` from `Block` to `Block`
and `Contains` from `Block` to `Instruction`. An instruction's form can be a
modeled enum payload field. All its variants share the same vertex key and
participate in the same edge families.

## Construct a graph

The generated Go package exposes a record per vertex family, an edge record
per edge family, and a `GraphInput` with slices for vertices, edges, and root
sets. Edge endpoints and roots use their declared families' key types.

~~~go
result := symbolsmodel.Key{ID: 0}
dependency := symbolsmodel.Key{ID: 1}

built := defgraph.NewGraph(defgraph.GraphInput{
    Bindings:   []defgraph.Binding{{DefKey: result}, {DefKey: dependency}},
    Reads:      []defgraph.ReadsEdge{{From: result, To: dependency}},
    ResultUses: []symbolsmodel.Key{result},
})
if built.IsErr() {
    return built
}
graph := built.Value().UnwrapOr(defgraph.Graph{})
neighbors := graph.ReadsFrom(0)
~~~

`NewGraph` rejects duplicate vertex keys within a family and undeclared edge
endpoints or roots. It accepts cycles and repeated edges or roots. The
constructor returns a `lean.Result[Graph, GraphError]`. It assigns vertex
indices in input order and builds one immutable array of neighbor arrays
per edge family. `ReadsFrom` returns the destination indices for one
binding. It returns an empty row for a binding with no outgoing edges and
`None` for an invalid index. Each row preserves the input order and
repetition of its edges. `Bindings()` returns the vertex array, and
`ResultUses()` returns the indices in the named root set.

## Generate Go and Lean

Register the schema as a stage with the [Composer](generation.md). Include
the stages that provide its modeled field types as direct dependencies.
MiniCalc's graph stage depends on `symbols` for `symbolsmodel.Key`. Run its
generator from the module root:

~~~console
go run -tags=gosetta ./examples/minicalc/tools/graphgen
go tool go-lean transpile ./examples/minicalc/internal/analysis/deadcode/internal/defgraph/model
lake build
~~~

The stage emits `graph_gen.go`, modeled graph types in `model/types_gen.go`,
and `spec_gen.lean`. The Lean specification defines keyed relationships such
as `Graph.HasReads` over the translated adjacency arrays. Its
`Graph.WellFormed` predicate checks unique keys, one row per source vertex,
and in-bounds destinations and roots. The same graph value can go directly
to a [graph analysis](graph-analysis.md).
