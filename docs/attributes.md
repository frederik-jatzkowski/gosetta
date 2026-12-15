# Annotate an AST

An Attribute Pass builds a fresh AST with one additional field on the
variants selected by its rules. The upstream grammar supplies the traversal
and field shapes. Each pass preserves the earlier fields. A variant without a
rule is rebuilt with its transformed children.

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
        Compute(parseDeclaredType, resolved.LetStmt.UseTypeName).
        IndexBy(resolved.LetStmt.UseDefKey).
    EndRule()
```

`Compute` calls a named Go function with the selected inputs. `IndexBy`
uses the value computed by the same rule, and `EndRule` registers it. An indexed
pass returns the annotated program and an index for downstream passes.
`FromIndex` reads that index using a generated key accessor. The original
definition table remains read-only.

Use `Use` for constant attribute values, `FromChild` to copy a child
attribute, and `ChildAttribute` to pass one as a helper argument.
Use `ReferenceKey(table, nameSelector)` as a helper argument to resolve
a reference against a specific table. A helper can take keys from several
tables, each with its own Go key type.
Children are visited left to right before the current node's attribute is
computed. A helper can return a value or a `lean.Result` with a
`CompileError`. The pass returns the first failure.

Use a [Validation Pass](validation.md) to check rules against the annotated
tree once the required attributes are available.

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `NewAttrPass(upstream).Attribute[T](field)` | Define the name and type of the new field. |
| `Rule[Variant]()`, `EndRule()` | Open and register a rule for a concrete input variant. |
| `Use(value)`, `Compute(fn, args...)` | Attach a constant or call a named helper. Helper arguments can include generated field selectors. |
| `FromChild(selector)`, `ChildAttribute(selector)` | Copy the child’s resolved attribute or supply it to `Compute`. |
| `FromDeclaration(table)`, `FromReference(table, selector)` | Attach the current declaration’s key or resolve a selected name in the table. |
| `ReferenceKey(table, selector)` | Supply a resolved reference key to `Compute`. |
| `IndexBy(selector)` | Store the computed attribute under a key read from this node. |
| `Index(stage)`, `FromIndex(index, selector)` | Refer to an upstream index and read an attribute by the selected key. |

The pass evaluates rules bottom-up, visiting children left to right.
