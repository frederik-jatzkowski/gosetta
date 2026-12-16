# Define a parser

A syntax tool uses one grammar for two generation stages. The AST stage
writes flat payload structs in the modeled package and asks go-lean to
generate its enum backing code. The parser stage writes ordinary Go into
a separate package. Its generated tables and stack machinery do not enter
the Lean model.

## Describe the grammar

Use `NonTerminal` to name an AST sort and pass the entry sort as the first argument to `Spec`. Each production names its AST variant and lists the symbols in order. The first variant of each sort is its zero value, so put a finite case first.

~~~go
f := gosetta.NewSyntaxFactory()
expr := f.NonTerminal("Expr")
spec := f.Spec(expr,
    f.Productions(
        f.Production(expr, "IntLit", f.Payload[tokens.IntToken]("Value")),
        f.Production(expr, "AddExpr",
            f.Child(expr, "Left"),
            f.Term[tokens.PlusToken](),
            f.Child(expr, "Right"),
        ),
    ),
    f.Precedence(f.Left(f.Term[tokens.PlusToken]())),
)
~~~

`Term[TokenType]()` matches a terminal and `NonTerm(sort)` matches a nonterminal. `Child` binds a matched AST value to a field. `Payload[TokenType](field)` binds a token's sole exported payload field. A production with no symbols matches empty input.

Use the optional `Precedence` block for associativity and precedence. `Left(term, sameLevel...)` and `Right(term, sameLevel...)` each declare one level. Pass levels in increasing precedence.

The generator reports unresolved
shift/reduce conflicts and any reduce/reduce conflicts. A token can be
valid in the lexer and still produce a syntax error if the grammar
never accepts it.

## Compose and call the parser

Register `f.AST(spec)` as the `syntax` stage with `LeanEnums: true`, then
register `f.Parser(spec, "syntax")` as `syntax/parser` with the lexer and AST
stages as dependencies. The parser builder obtains the AST import path from
the composer using the supplied AST stage name.
The AST transaction installs `ast_gen.go` and `lean.gen.go` together.

MiniCalc's `parser.Parse` accepts a `lean.ByteArray` and returns
`lean.Result[syntax.Program, syntax.CompileError]`. It returns the first
lexical error from scanning. If scanning succeeds, parsing stops at its
first syntax error. Neither scanner nor parser recovers after failure.
The standalone token kind text codec retains its Go marshaling signatures.

The typed parser dependency remains outside Lean proofs until go-lean
supports non-scalar abstract function signatures. The AST itself can be
modeled and checked today.

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `NewSyntaxFactory()`, `Spec(start, productions, precedence...)` | Build a grammar with a required productions block and optional precedence block. |
| `NonTerminal(name)`, `Production(sort, variant, symbols...)` | Name a sort and define an alternative that constructs a variant. |
| `Term[Token]()`, `NonTerm(sort)` | Match a token or a nonterminal without binding a field. |
| `Payload[Token](field)`, `Child(sort, field)` | Bind a token payload or a parsed child. |
| `Productions(rules...)`, `Precedence(levels...)` | Group grammar alternatives and precedence levels. |
| `Left(term, sameLevel...)`, `Right(term, sameLevel...)` | Declare one precedence level with its associativity. |
| `AST(spec)`, `Parser(spec, astStage)` | Build the AST and parser stages. |
