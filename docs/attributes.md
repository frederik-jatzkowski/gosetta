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

Generate that spec before compiling the pass and its helpers. The pass spec
supplies a rule for every declared variant:

```go
func Spec() *gosetta.AttrSpec {
    f := gosetta.Attributes().PassFactory(declaredtree.Spec(), resolved.Spec())
    return f.Pass(
        f.Indices(),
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
A downstream pass declares that dependency with `f.IndexFrom(producer)`
in its `f.Indices(...)` block and passes the handle after the helper in
`Compute(helper, index)`. The helper receives the concrete index after
the node. With multiple indices, their order on the rule is the parameter
order.

Add `.Abstract()` to the pass if a `Compute` helper uses Go that go-lean cannot
model, and put that helper outside the `model` package. The pass can still
publish an index. See [the example for numbers](validation.md#use-go-that-go-lean-cannot-model).

Use a [validation pass](validation.md) to check the tree after the required
attributes are available.

See [MiniCalc](minicalc.md) for a consumer using the declared-type index
and [Generation](generation.md) for the clean-checkout build order.
