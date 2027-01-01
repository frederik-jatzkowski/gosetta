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
	f := gosetta.Passes().DefinitionFactory(syntax.Spec())
	return f.Pass(f.Namespace("variables",
		f.Declarations(
			f.Declare(syntax.LetStmt.UseName, f.VisibleAfter[syntax.LetStmt]()),
		),
		f.Scopes(
			f.IndependentScope[syntax.ProgramNode](),
		),
	))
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
- A variant can declare a name and open a scope, like a function. The name
  then belongs to the surrounding scope, not to the one that the variant opens.
- `VisibleIn[Anchor]()` activates the binding on entry to the nearest
  matching node, including the declaration itself. Use a block anchor
  to hoist a declaration across its enclosing block.
- `VisibleAfter[Anchor]()` activates the binding on exit from the nearest
  matching node. Choose the declaration or an enclosing variant that
  marks the end of the construct.

A grammar with blocks and function declarations could use:

```go
f := gosetta.Passes().DefinitionFactory(syntax.Spec())
spec := f.Pass(f.Namespace("names",
    f.Declarations(
        f.Declare(syntax.FunctionDecl.UseName, f.VisibleIn[syntax.Block]()),
        f.Declare(syntax.LetStmt.UseName, f.VisibleAfter[syntax.LetStmt]()),
    ),
    f.Scopes(
        f.IndependentScope[syntax.ProgramNode](),
        f.ShadowingScope[syntax.Block](),
    ),
))
```

Group name and visibility rules in `Declarations` and scope rules in the `Scopes` block. Each declaration gets a key in traversal order. Multiple declaration rules
share the table and key sequence. Duplicate names in the same frame fail
the pass with the code `definitions.duplicate_name`, a message such as
`duplicate declaration "x"`, and the span of the second declaration's node.
Running out of keys reports `definitions.too_many`. The generator rejects a visibility anchor if a declaration can
be reached without it. Scopes can
nest through recursive sorts, also through lists and optional parts.

## Use the table

The generated `Run(program)` returns a `lean.Result` containing the
definition table or shared diagnostics. `DefTable.Lookup(key)` reads
the binding and its final visibility timestamp. To resolve names in an
Attribute Pass, use `FromDeclaration` and `FromReference` with a table
producer spec such as `symbols.Spec()`. The generated passes
share occurrence numbering, so the spec only needs to select the name.

## Separate namespaces

Names of different namespaces don't conflict. If functions and variables may have the
same name, give each its own `Namespace` with its declarations and scopes:

```go
return f.Pass(
	f.Namespace("functions",
		f.Declarations(f.Declare(ast.Function.UseName, f.VisibleIn[ast.Program]())),
		f.Scopes(f.IndependentScope[ast.Program]()),
	),
	f.Namespace("variables",
		f.Declarations(
			f.Declare(ast.Global.UseName, f.VisibleAfter[ast.Global]()),
			f.Declare(ast.Variable.UseName, f.VisibleIn[ast.Function]()),
		),
		f.Scopes(f.IndependentScope[ast.Program](), f.ShadowingScope[ast.Function]()),
	),
)
```

One attribute pass can then resolve all names. A reference names its namespace, and the
generator rejects one that the table doesn't have:

```go
f.For[ast.Function]().FromDeclaration(table),
f.For[ast.Call]().FromReference(table, "functions", ast.Call.UseFunction),
f.For[ast.VariableRead]().FromReference(table, "variables", ast.VariableRead.UseName),
```

- A scope rule only affects its own namespace. The same variant can open a scope in
  several namespaces.
- A variant declares a name in at most one namespace.
- All namespaces share one key sequence, so a key identifies a declaration without its
  namespace.
- A variant that refers to names of two namespaces needs a second attribute pass.

## Generate and verify

Run the generation task from the module root to rebuild the MiniCalc definition pass and its consumers.

~~~console
task gosetta:generate
go test ./examples/minicalc/internal/symbols
go tool go-lean verify ./examples/minicalc/internal/symbols/...
~~~

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `Passes().DefinitionFactory(upstream)`, `Pass(namespaces...)` | Build a definition walk from one or more namespaces. |
| `Namespace(name, declarations, scopes)` | Group declarations with the scopes of their names. |
| `Declarations(rules...)`, `Scopes(rules...)` | Group the two classes of rules. |
| `IndependentScope[Variant]()`, `ShadowingScope[Variant]()` | Open a scope with outer bindings hidden or accessible, respectively. |
| `Declare(nameSelector, visibility)` | Select a declaration variant and its generated string accessor. |
| `VisibleIn[Anchor]()`, `VisibleAfter[Anchor]()` | Activate a binding on entry to or exit from the nearest matching anchor. |
| `FromDeclaration(producer)`, `FromReference(producer, namespace, selector)` | Bind an attribute rule to the selected definition producer. |
