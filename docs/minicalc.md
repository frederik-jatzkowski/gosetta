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
