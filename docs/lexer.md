# Define a lexer

Use `NewTokenSpec()` in a `gosetta`-tagged `Spec` function and declare rules
in priority order. The composer supplies the Go package name.

~~~go
func Spec() *gosetta.TokenSpec {
	return gosetta.NewTokenSpec().
		Symbol("Let", "let").
		Pattern("Ident", "[a-z][a-z0-9]*").String("Name").EndPattern().
		Pattern("Int", "[0-9]+").Int64("Val").EndPattern().
		Symbol("Plus", "+").
		Skip("Whitespace", `[ \t\r\n]+`)
}
~~~

Register the returned builder with the [composer](generation.md).

- `Symbol` matches the bytes of a literal string exactly.
- `Pattern` opens a byte-pattern rule. Use `String(field)` to retain the
  matched text or `Int64(field)` to parse a base-ten signed integer. Finish
  with `EndPattern()`, which also works directly for a rule with no payload.
  Rule and payload field names use exported Go identifiers.
- `Skip` matches a byte pattern and consumes its input without emitting a token.

Patterns concatenate ASCII literals and character classes such as
`[a-zA-Z_0-9]`. Put `+`, `*`, or `?` after a literal or class to match one
or more, zero or more, or zero or one occurrence. Use `\t`, `\r`, and
`\n` for whitespace escapes and a backslash before a pattern metacharacter
to match it literally. Patterns must consume at least one byte.

The generated `tokens_gen.go` provides `Lex([]byte) lean.Result[[]Token, LexError]`,
`TokenKind` constants such as `TokenKindLet`, and value variants such as
`LetToken{}` and `IdentToken{Name: "x"}`. Each token exposes a `Kind()`
method.

At each position, the scanner chooses the rule that consumes the most
bytes and uses declaration order to break ties. It stops at the first
unmatched byte or failed integer conversion and returns a `LexError` with the byte offset and message.

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `NewTokenSpec()` | Start an ordered set of lexer rules. |
| `Symbol(name, literal)` | Emit a token for an exact byte sequence. |
| `Pattern(name, pattern)` | Start a token rule using the lexer’s byte-pattern syntax. |
| `String(field)`, `Int64(field)` | Capture the matched text or parse it as a decimal integer. |
| `EndPattern()` | Register a pattern with or without a payload. |
| `Skip(name, pattern)` | Consume a match without emitting a token. |

The longest match wins. Rule order breaks ties.
