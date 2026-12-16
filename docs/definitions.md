# Collect definitions

A Definition Pass collects declarations into an immutable binding table.
The upstream syntax, IR, or attribute spec supplies the tree shape and child
order. List elements are visited left to right. The
Definition Pass spec chooses which variants introduce scopes, which variants
declare names, and when each binding becomes visible.

## Declare names and scopes

MiniCalc opens one scope for the program and declares a name for each
`LetStmt`. Pass the generated string accessor as a method expression.

```go
func Spec() *gosetta.DefSpec {
    return gosetta.NewDefPass(syntax.Spec()).
        IndependentScope[syntax.ProgramNode]().
        Declare[syntax.LetStmt](syntax.LetStmt.UseName).
            VisibleAfter[syntax.LetStmt]().
        EndDeclare()
}
```

In `let x: int = 10; x`, the final expression can see `x` because the
statement has exited. In `let x: int = x; x`, the initializer cannot see
its own declaration. The [Attribute Pass](attributes.md) reports that
unresolved reference when it resolves names.

## Nested scopes and visibility

- `IndependentScope[Variant]()` opens a frame without access to outer bindings.
- `ShadowingScope[Variant]()` opens a frame that can read visible bindings in
  its parent. A visible inner binding takes precedence over the same name
  in an outer frame.
- `VisibleIn[Anchor]()` activates the binding on entry to the nearest
  matching node, including the declaration itself. Use a block anchor
  to hoist a declaration across its enclosing block.
- `VisibleAfter[Anchor]()` activates the binding on exit from the nearest
  matching node. Choose the declaration or an enclosing variant that
  marks the end of the construct.

A grammar with blocks and function declarations could use:

```go
gosetta.NewDefPass(syntax.Spec()).
    IndependentScope[syntax.ProgramNode]().
    ShadowingScope[syntax.Block]().
    Declare[syntax.FunctionDecl](syntax.FunctionDecl.UseName).
        VisibleIn[syntax.Block]().
    EndDeclare().
    Declare[syntax.LetStmt](syntax.LetStmt.UseName).
        VisibleAfter[syntax.LetStmt]().
    EndDeclare()
```

Use `EndDeclare()` to register each rule after selecting its visibility
anchor. Each declaration gets a key in traversal order. Multiple declaration rules
share the table and key sequence. Duplicate names in the same frame fail
the pass. The generator rejects a visibility anchor if a declaration can
be reached without it. Recursive blocks can nest through a directly
recursive AST sort. Mutual recursion across sorts is unsupported.

## Use the table

The generated `Run(program)` returns a `lean.Result` containing the
definition table or a typed `CompileError`. `DefTable.Lookup(key)` reads
the binding and its final visibility timestamp. To resolve names in an
Attribute Pass, use `FromDeclaration` and `FromReference` with a table
handle such as `symbols.Spec().Table("symbols")`. The generated passes
share occurrence numbering, so the spec only needs to select the name.

## Generate and verify

From the module root, the symbols tool regenerates the
[MiniCalc pipeline](minicalc.md#3-collect-definitions) through definition
collection.

~~~console
go run -tags=gosetta ./examples/minicalc/tools/symbolsgen
go test ./examples/minicalc/internal/symbols
go tool go-lean verify ./examples/minicalc/internal/symbols
~~~

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `NewDefPass(upstream)` | Derive the definition walk from a syntax, IR, or attribute spec. |
| `IndependentScope[Variant]()`, `ShadowingScope[Variant]()` | Open a scope at the variant, with outer bindings hidden or accessible, respectively. |
| `Declare[Variant](nameSelector)` | Select a declaration variant and its generated string accessor. |
| `VisibleIn[Anchor]()`, `VisibleAfter[Anchor]()` | Make the declaration visible on entry to or exit from the nearest matching anchor. |
| `EndDeclare()` | Register the declaration and its visibility rule. |
| `Table(stage)` | Refer to this spec’s generated table by composer stage name. |
