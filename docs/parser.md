# Define a parser

A syntax tool uses one grammar for two generation stages. The AST stage
writes flat payload structs and enum declarations in the modeled package.
Run go-lean explicitly to generate the enum backing code. The parser stage writes ordinary Go into
a separate package. Its generated tables and stack machinery do not enter
the Lean model.

## Describe the grammar

Use `NonTerminal` to name an AST sort and pass the entry sort as the first argument to `Spec`. Each production names its AST variant and lists the symbols in order. The first variant of each sort is its zero value, so put a finite case first.

~~~go
f := gosetta.Syntax().SyntaxFactory(build.Types())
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

## Lists and optional parts

`List` binds any number of elements to a `lean.List` field in source order, and
`NonEmptyList` requires at least one. `Optional` binds a part that may be absent
to a `lean.Option` field. All three take a sort and a field name.

~~~go
comma, semicolon := f.Term[tokens.CommaToken](), f.Term[tokens.SemicolonToken]()

f.Production(fn, "FnDecl",
    f.Term[tokens.FnToken](), f.Payload[tokens.IdentToken]("Name"),
    f.Term[tokens.LParenToken](),
    f.List(param, "Params").DelimitedBy(comma).AllowTrailing(),
    f.Term[tokens.RParenToken](),
    f.Optional(result, "Result"),
    f.Term[tokens.LBraceToken](),
    f.List(stmt, "Body").DelimitedBy(semicolon).RequireTrailing(),
    f.Term[tokens.RBraceToken](),
)
~~~

| List | Accepted input |
| --- | --- |
| `f.List(item, "Items")` | `a b c` |
| `.DelimitedBy(comma)` | `a, b, c` |
| `.DelimitedBy(comma).AllowTrailing()` | `a, b, c` or `a, b, c,` |
| `.DelimitedBy(comma).RequireTrailing()` | `a, b, c,` |

An empty list has no delimiter, also with `RequireTrailing`. Brackets belong to
the surrounding production.

A delimiter is a sequence of one or more `Term` and `NonTerm` symbols. To accept
alternatives, use a nonterminal with one production for each. The AST does not
contain delimiters, so generation rejects a delimiter that binds a field. It also
rejects one that can match empty input.

Elements and optional parts are sorts. For a list of identifiers, add a sort with
one payload. The grammar must stay unambiguous. For example, a list without a
delimiter cannot be followed by its own element.

## Source spans

Every generated node has the field `Span lean.Option[build.SourceSpan]` and
the accessor `UseSpan`. The grammar does not mention them, and the names
`Span` and `UseSpan` are reserved. The parser sets the span:

- A node covers its first to its last non-empty symbol, including delimiters
  such as parentheses.
- A list element excludes the delimiter after it. The parent includes all of
  them. Lists and optional parts have no span of their own, and an absent part
  or an empty list does not extend its parent.
- An empty production has zero width. It starts at the next token, or at the
  end of the input.

Later passes keep the spans. Nodes that you build by hand can use
`lean.None[build.SourceSpan]()`. Helpers modeled in Lean must set the field,
because go-lean requires complete record literals.

The `build` package cannot import the syntax package, since the syntax tree
uses its span type.

## Compose and call the parser

Generate the AST with `syntax.Spec().Generate()` and run `go tool go-lean generate ./internal/syntax` (using your syntax package path). In the parser package,
define `Spec()` with `f.Parser(syntax.Spec())` and generate it after the AST and
lexer. Compose the parser in a frontend pipeline as `f.Pipeline(parser.Spec())`.

`parser.Parse` takes a `lean.ByteArray` and returns
`lean.Result[syntax.Program, build.Diagnostics]`. It forwards lexical
diagnostics from the scanner and stops at the first syntax error, which has
the code `syntax.unexpected_token` and the span of that token. At the end of
the input the span has zero width. The Lean
frontend calls a parser operation under the generated diagnostic contract.

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `Syntax().SyntaxFactory(build.Types())`, `Spec(start, productions, precedence...)` | Build a grammar with a required productions block and optional precedence block. |
| `NonTerminal(name)`, `Production(sort, variant, symbols...)` | Name a sort and define an alternative that constructs a variant. |
| `Term[Token]()`, `NonTerm(sort)` | Match a token or a nonterminal without binding a field. |
| `Payload[Token](field)`, `Child(sort, field)` | Bind a token payload or a parsed child. |
| `List(sort, field)`, `NonEmptyList(sort, field)` | Bind a list of parsed children. |
| `DelimitedBy(symbol, rest...)`, `AllowTrailing()`, `RequireTrailing()` | Set the delimiter of a list and whether it may or must follow the last element. |
| `Optional(sort, field)` | Bind a child that may be absent. |
| `Productions(rules...)`, `Precedence(levels...)` | Group grammar alternatives and precedence levels. |
| `Left(term, sameLevel...)`, `Right(term, sameLevel...)` | Declare one precedence level with its associativity. |
| `AST(spec)`, `Parser(spec, astStage)` | Build the AST and parser stages. |
