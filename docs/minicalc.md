# MiniCalc

The first compiler stage is the [lexer](lexer.md) in
`examples/minicalc/internal/tokens`. The tagged `tools/tokensgen` executable
registers its spec with Gosetta. It emits `tokens_gen.go` with typed token
values and a scanner that builds with the default tags.

~~~console
go run -tags=gosetta ./examples/minicalc/tools/tokensgen
go build ./examples/minicalc/...
go test ./examples/minicalc/internal/tokens
~~~

For `let x: int = 10; x + 2`, the scanner returns `LetToken`,
`IdentToken{Name: "x"}`, `ColonToken`, `TypeIntToken{Name: "int"}`, `AssignToken`,
`IntToken{Val: 10}`, `SemicolonToken`, `IdentToken{Name: "x"}`,
`PlusToken`, and `IntToken{Val: 2}`. Whitespace is ignored.
`let` is a keyword while `letter` remains a single identifier because it
matches more input.


## Parse a program

Run the tagged syntax tool to regenerate the lexer and both
[syntax stages](parser.md).

~~~console
go run -tags=gosetta ./examples/minicalc/tools/syntaxgen
go test ./examples/minicalc/internal/syntax/...
go run github.com/frederik-jatzkowski/go-lean/cmd/go-lean verify ./examples/minicalc/internal/syntax
~~~

With input `let x: int = 10; x + 2 * 3`, `parser.Parse` returns a program
with one declaration and a final `AddExpr`. The addition has `VarExpr{x}`
as its left operand and `MulExpr` as its right operand. Parentheses, as in
`(x + 2) * 3`, produce a `GroupExpr` around the inner expression. The recursive
`Statements` sort stores declarations in source order through
`MoreStatements{Head, Tail}` and ends in `EmptyStatements`.

The Go parser package builds with default tags. Only the AST package is
transpiled to Lean. The parser returns a typed lexical or syntax failure as
soon as its active stage detects one.

## Collect definitions

Run the tagged symbols tool to generate the persistent definition table.
The [Definition Pass guide](definitions.md) covers nested scopes,
visibility anchors, and table lookups.

~~~console
go run -tags=gosetta ./examples/minicalc/tools/symbolsgen
go test ./examples/minicalc/internal/symbols
go run github.com/frederik-jatzkowski/go-lean/cmd/go-lean verify ./examples/minicalc/internal/symbols
~~~

The symbols spec derives its traversal from the upstream syntax spec:

```go
gosetta.NewDefPass(syntax.Spec()).
    IndependentScope[syntax.ProgramNode]().
    Declare[syntax.LetStmt](syntax.LetStmt.UseName).
    VisibleAfter[syntax.LetStmt]()
```

Each declaration rule supplies a generated string accessor and a visibility
boundary. `VisibleAfter[Anchor]()` activates the name at the nearest matching
ancestor's exit. `VisibleIn[Anchor]()` activates it at that node's entry.
The anchor may be the declaration itself. All declaration variants share
one table and one sequence of keys. Use `DefTable.Lookup` to obtain the
activation timestamp, including when the timestamp depends on an exit.

For `let x: int = 10; let y: int = x + 20; y * 2`, keys 0 and 1 hold
bindings for `x` and `y`. MiniCalc's program opens an independent scope.
A language with blocks can use `ShadowingScope[Block]()` to retain access
to outer bindings. The current generator supports direct recursion and
reports mutual recursion between AST sorts during generation. The Lean
check verifies the traversal and lookup after insertion.

## Resolve, infer, and validate types

Each generator registers its own stage and its prerequisites. Use
`validationgen` to regenerate the complete pipeline through validation.

~~~console
go run -tags=gosetta ./examples/minicalc/tools/resolvegen
go run -tags=gosetta ./examples/minicalc/tools/declaredtypesgen
go run -tags=gosetta ./examples/minicalc/tools/inferencegen
go run -tags=gosetta ./examples/minicalc/tools/validationgen
~~~

For `let x: int = 10; let y: int = x + 20; y * 2`:

1. Resolve attaches key 0 to the declaration and use of `x`, and key 1 to
   the declaration and use of `y`. A self-reference in an initializer fails
   because the declaration becomes visible only after its statement exits.
2. Declared Types reads each declaration's type spelling, attaches the
   corresponding type, and indexes it by definition key.
3. Inference reads that index to type variable references. It visits both
   operands before typing arithmetic expressions, and carries the inner
   type through parentheses.
4. Validation compares the declared and inferred types of each initializer.
   The inferred tree is the result on success. A typed error from inference
   takes precedence over any initializer mismatch.

See [Annotate an AST](attributes.md) and [Validate an AST](validation.md)
for the pass APIs.
