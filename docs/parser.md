# Define a parser

A syntax tool uses one grammar for two generation stages. The AST stage
writes flat payload structs in the modeled package and asks go-lean to
generate its enum backing code. The parser stage writes ordinary Go into
a separate package. Its generated tables and stack machinery do not enter
the Lean model.

## Describe the grammar

Use `NonTerminal` to name an AST sort and Go 1.27 generic methods to refer
to concrete lexer tokens. Select the entry sort with `Start`.
Productions define the grammar's symbols in declaration order. The first
variant of each sort is its zero value, so put a finite case first.

~~~go
expr := gosetta.NonTerminal("Expr")
spec := gosetta.NewSyntaxSpec().
    Start(expr).
    Production(expr).
        Payload[tokens.IntToken]("Value").
        As("IntLit").
    EndProduction().
    Production(expr).
        Child(expr, "Left").
        Term[tokens.PlusToken]().
        Child(expr, "Right").
        As("AddExpr").
    EndProduction().
    Left[tokens.PlusToken]()
~~~

`Term[TokenType]()` matches a terminal and `NonTerm` matches a nonterminal.
`Child` also binds the matched AST value to a field. `Payload[TokenType](field)` binds a token's
sole exported payload field, which the generator resolves before emitting
the parser. `As` names the AST variant constructed by the production.
`EndProduction` registers the rule. A production with no symbols between
`Production` and `As` matches empty input.

Precedence levels increase in declaration order. `Left[TokenType]()` and
`Right[TokenType]()` each start a new level with the specified associativity.
`SamePrecedence[TokenType]()` adds an operator to the preceding level.
The generator reports unresolved
shift/reduce conflicts and any reduce/reduce conflicts. A token can be
valid in the lexer and still produce a syntax error if the grammar
never accepts it.

## Compose and call the parser

Register `spec.AST()` as the `syntax` stage with `LeanEnums: true`, then
register `spec.Parser("syntax")` as `syntax/parser` with the lexer and AST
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
| `NonTerminal(name)`, `NewSyntaxSpec().Start(sort)` | Declare a grammar sort and select the entry sort. |
| `Production(sort)` | Start a production for that sort. |
| `Term[Token]()`, `NonTerm(sort)` | Match a token or a nonterminal without binding a field. |
| `Payload[Token](field)`, `Child(sort, field)` | Bind a token payload or a parsed child to an AST field. |
| `As(variant).EndProduction()` | Name the AST variant and register the production. |
| `Left[Token]()`, `Right[Token]()` | Start a new, higher precedence level with the specified associativity. |
| `SamePrecedence[Token]()` | Add a token to the previous level. |
| `AST()`, `Parser(astStage)` | Build the AST and parser stages from the same syntax spec. |
