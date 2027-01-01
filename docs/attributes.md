# Attribute passes

An attribute pass builds a fresh tree with one additional field on the
selected variants and preserves earlier fields. A variant without a rule is
rebuilt with its transformed children. The pass visits children left to
right and returns the first failure.

An attribute tree spec chooses which variants gain a field. In the stage's
`tree` package, describe that shape using upstream node types:

```go
func Spec() *gosetta.AttrTreeSpec[types.Type] {
    f := gosetta.Attributes().TreeFactory[types.Type]()
    return f.From(resolvedtree.Spec(), "DeclaredType",
        f.On[resolvedmodel.LetStmt](),
    )
}
```

`f.OnAll()` gives the field to every variant. It replaces the list of `On` targets.

An attribute is a scalar or a named struct of these, but not a list. If a pass decides
something of variable length, such as the registers that a call has to save, lower to an
IR with a `Field[lean.List[T]]` instead.

The output package contains new Go types for all sorts of the tree, also for those
without the field. A helper that takes a node of the input tree cannot be used for the
output tree. Keep what many passes need, such as types, in a plain Go value.

The pass spec
supplies a rule for every declared variant:

```go
func Spec() *gosetta.AttrSpec {
    f := gosetta.Attributes().PassFactory(declaredtree.Spec(), resolved.Spec())
    return f.Pass(
        f.Rules(
            f.For[resolvedmodel.LetStmt]().
                Compute(declaredmodel.InferDeclaredType).
                IndexBy(resolvedmodel.LetStmt.UseDefKey),
        ),
    )
}
```

`PassFactory` infers the attribute type from the output tree spec. The
explicit form here is `gosetta.Attributes().PassFactory[types.Type](declaredtree.Spec(), resolved.Spec())`.

`Use` supplies a constant. `FromDeclaration` and `FromReference` query a
definition table using the [scope and visibility rules](definitions.md).
A `Compute` helper receives the rebuilt output variant
with its children's attributes already populated. The current node's new
field starts at its zero value. Return a `lean.Result` with the attribute
value or the compiler's diagnostics. A helper can read a child's field
directly or use a function that handles the child variants.

The pass keeps source spans, so a helper can report an error at its node:

```go
return lean.Err[types.Type](lean.Cons(
    build.NewDiagnostic("declared", "declared.failure", "unknown declared type", node.Span),
    build.Diagnostics{},
))
```

An attribute cannot be named `Span` on a node that has a source span.

The generated pass reports these errors itself, with the span of the node:

| Code | Message | Cause |
| --- | --- | --- |
| `attribute.unresolved_name` | `unresolved name "x"` | `FromReference` finds no visible declaration. |
| `attribute.missing_declaration` | `missing declaration` | `FromDeclaration` finds no key for the node. |
| `attribute.duplicate_key` | `duplicate attribute key` | `IndexBy` selects the same key twice. |

`IndexBy` stores a successful result under a key read from the input node.
A rule of a later pass names the producer after the helper, for example
`Compute(inferredmodel.InferVarExpr, declared.Spec())`. The helper takes the
node and then the index. With several producers, it takes the indexes in the
order in which the rule names them. Checks of a
[validation](validation.md#read-an-index) and rewrites of a
[transform](transform.md#read-an-index) read indexes in the same way.

A `Compute` helper that uses Go outside go-lean's subset can be opaque. See
[the example for numbers](validation.md#use-go-that-go-lean-cannot-model).

## Carry a state through the tree

A `Compute` helper sees only its own node, so it cannot count nodes or hand out
unique names. A stateful pass also gives its helpers a state, and each helper
returns the attribute together with the next state. This pass gives every node
an ID:

```go
// identified/tree/spec.go
func Spec() *gosetta.AttrTreeSpec[uint64] {
	f := gosetta.Attributes().TreeFactory[uint64]()
	return f.From(typedtree.Spec(), "ID", f.OnAll())
}

// identified/spec.go
func Spec() *gosetta.StatefulAttrSpec {
	f := gosetta.Attributes().StatefulPassFactory[uint64](identifiedtree.Spec(), typed.Spec())
	return f.Pass(identifiedmodel.First, f.Rule(identifiedmodel.Next))
}
```

```go
package identifiedmodel

type Step struct{ Attribute, State uint64 }

//golean:export
func First(_ typedmodel.Program) uint64 { return 1 }

//golean:export
func Next(id uint64) lean.Result[Step, build.Diagnostics] {
	return lean.Ok[Step, build.Diagnostics](Step{Attribute: id, State: id + 1})
}
```

- The type argument of `StatefulPassFactory` is the type of the state, a scalar
  or a named struct. `First` computes the first state from the program.
- `Rule` takes one helper for all variants that have the attribute. It receives
  only the state. `Rules(f.For[S]().Compute(helper), ...)` takes one helper per
  variant, which receives the state and the rebuilt output variant.
- Helpers return a struct of your own with exactly the fields `Attribute` and
  `State`, in a `lean.Result`.
- The state visits children before their parent and lists from left to right.
  Variants without the attribute pass it on unchanged. It is dropped at the end
  of the pass.

A lowering can use the IDs to name registers and labels, for example as a pair
of a node's ID and a role. A pass that adds nodes invalidates the IDs, so number
the tree after it.

Stateful passes do not read or publish indices. If a helper needs a fact about
another node, attach it with an ordinary attribute pass first.

Use a [validation pass](validation.md) to check the tree after the required
attributes are available.

See [MiniCalc](minicalc.md) for a consumer using the declared-type index
and [Generation](generation.md) for the generation command.
