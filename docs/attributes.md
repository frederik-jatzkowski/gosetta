# Annotate a tree

An Attribute Pass builds a fresh tree with one additional field on the
variants selected by its rules. The upstream tree schema supplies the traversal
and field shapes. Each pass preserves the earlier fields. A variant without a
rule is rebuilt with its transformed children. Use a syntax, IR, or attribute
spec as the input. For child lists, the helper receives the rebuilt elements
in their original order.

## Resolve names

```go
func Spec() *gosetta.AttrSpec {
	bindings := gosetta.NewDefPassFactory(syntax.Spec()).Table(symbols.Spec(), "symbols")

	f := gosetta.NewAttrPassFactory[symbols.Key](syntax.Spec(), "DefKey")
	return f.Pass(
		f.For[syntax.LetStmt]().FromDeclaration(bindings),
		f.For[syntax.VarExpr]().FromReference(bindings, syntax.VarExpr.UseName),
	)
}
```

The table handle names a composer dependency. A declaration lookup finds
the binding assigned at that AST occurrence. A reference lookup also receives
the name and applies the [Definition Pass's scope and visibility rules](definitions.md).

## Compute and index attributes

```go
func Spec() *gosetta.AttrSpec {
	f := gosetta.NewAttrPassFactory[types.Type](resolved.Spec(), "DeclaredType")
	return f.Pass(
		f.For[resolved.LetStmt]().ComputeResult(inferDeclaredType).IndexBy(resolved.LetStmt.UseDefKey),
	)
}
```

`Compute` takes a helper returning the attribute value directly. `ComputeResult` takes a helper returning `lean.Result` with the pass’s generated `CompileError`. Both helpers receive the rebuilt output variant. Its children already have their attributes and its own new attribute has the zero value until the helper returns.

Call `IndexBy` on a rule to store its value under a key read from the source variant. The index receives the entry after the rule succeeds. An indexed pass returns the annotated program and an index for downstream passes. `Index(spec, stage)` refers to that index, and `FromIndex` reads it through a generated key accessor.

Use `Use` for constant attribute values and `FromChild` to copy a child attribute. Resolve keys needed by a helper in an upstream pass.

Children are visited left to right before the current node's attribute is
computed. A helper can return a value or a `lean.Result` with the attribute passâ€™s generated
`CompileError`. The pass returns the first failure.

Use a [Validation Pass](validation.md) to check rules against the annotated
tree once the required attributes are available.

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `NewAttrPassFactory[A](upstream, field)`, `Pass(rules...)` | Declare the new field and build its pass. |
| `For[Variant]()` | Bind a rule factory to a concrete upstream variant. |
| `Use(value)`, `Compute(helper)`, `ComputeResult(helper)` | Use a constant, an infallible computation, or a fallible computation. |
| `FromChild(selector)` | Copy the child’s resolved attribute. |
| `FromDeclaration(table)`, `FromReference(table, selector)` | Resolve the declaration or selected reference. |
| `rule.IndexBy(selector)` | Index the rule’s successfully computed value. |
| `Index(spec, stage)`, `FromIndex(index, selector)` | Refer to an upstream index and read an attribute by the selected key. |

The pass evaluates rules bottom-up, visiting children left to right.
