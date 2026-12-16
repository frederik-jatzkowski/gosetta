# Annotate a tree

An Attribute Pass builds a fresh tree with one additional field on the
variants selected by its rules. The upstream tree schema supplies the traversal
and field shapes. Each pass preserves the earlier fields. A variant without a
rule is rebuilt with its transformed children. Use a syntax, IR, or attribute
spec as the input. For child lists, the helper receives the rebuilt elements
in their original order.

## Resolve names

```go
bindings := symbols.Spec().Table("symbols")
return gosetta.NewAttrPass(syntax.Spec()).
    Attribute[symbols.Key]("DefKey").
    Rule[syntax.LetStmt]().
        FromDeclaration(bindings).
    EndRule().
    Rule[syntax.VarExpr]().
        FromReference(bindings, syntax.VarExpr.UseName).
    EndRule()
```

The table handle names a composer dependency. A declaration lookup finds
the binding assigned at that AST occurrence. A reference lookup also receives
the name and applies the [Definition Pass's scope and visibility rules](definitions.md).

## Compute and index attributes

```go
return gosetta.NewAttrPass(resolved.Spec()).
    Attribute[types.Type]("DeclaredType").
    Rule[resolved.LetStmt]().
        Compute(inferDeclaredType).
        IndexBy(resolved.LetStmt.UseDefKey).
    EndRule()
```

`Compute` calls a named Go function with the rebuilt output variant. Its children already have their attributes, and its own new attribute has the zero value until the helper returns. `IndexBy`
uses the value computed by the same rule, and `EndRule` registers it. An indexed
pass returns the annotated program and an index for downstream passes.
`FromIndex` reads that index using a generated key accessor. The original
definition table remains read-only.

Use `Use` for constant attribute values and `FromChild` to copy a child attribute. Resolve keys needed by a helper in an upstream pass.

Children are visited left to right before the current node's attribute is
computed. A helper can return a value or a `lean.Result` with the attribute pass’s generated
`CompileError`. The pass returns the first failure.

Use a [Validation Pass](validation.md) to check rules against the annotated
tree once the required attributes are available.

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `NewAttrPass(upstream).Attribute[T](field)` | Define the name and type of the new field. |
| `Rule[Variant]()`, `EndRule()` | Open and register a rule for a concrete input variant. |
| `Use(value)`, `Compute(fn)` | Attach a constant or call a named helper. The helper receives the rebuilt output variant. |
| `FromChild(selector)` | Copy the child’s resolved attribute. |
| `FromDeclaration(table)`, `FromReference(table, selector)` | Attach the current declaration’s key or resolve a selected name in the table. |
| `IndexBy(selector)` | Store the computed attribute under a key read from this node. |
| `Index(stage)`, `FromIndex(index, selector)` | Refer to an upstream index and read an attribute by the selected key. |

The pass evaluates rules bottom-up, visiting children left to right.
