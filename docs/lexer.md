# Define a lexer

Use `Syntax().TokenFactory(build.Types())` in a `gosetta`-tagged `Spec` function and declare rules
in priority order. Generation uses the package that defines the spec.

~~~go
func Spec() *gosetta.TokenSpec {
    f := gosetta.Syntax().TokenFactory(build.Types())
    return f.Spec(
        f.Symbol("Let", "let"),
        f.Pattern("Ident", "[a-z][a-z0-9]*", f.String("Name")),
        f.Pattern("Int", "[0-9]+", f.String("Text")),
        f.Symbol("Plus", "+"),
        f.Skip("Whitespace", "[ \t\r\n]+"),
    )
}
~~~

Generate the lexer with the [generation command](generation.md).

- `Symbol` matches the bytes of a literal string exactly.
- `Pattern` takes an optional payload descriptor. `String(field)` retains the
  matched text, also for numbers.
  Rule and payload field names use exported Go identifiers.
- `Skip` matches a byte pattern and consumes its input without emitting a token.

Patterns concatenate ASCII literals and character classes such as
`[a-zA-Z_0-9]`. Put `+`, `*`, or `?` after a literal or class to match one
or more, zero or more, or zero or one occurrence. Use `\t`, `\r`, and
`\n` for whitespace escapes and a backslash before a pattern metacharacter
to match it literally. Patterns must consume at least one byte.

Separate alternatives with `|`. They apply to the whole pattern, since there
are no groups, and none may be empty. Inside a class and as `\|`, the character
stands for itself. This token accepts binary, hexadecimal and decimal
numbers. The lexer and parser keep their text, and a later pass
[converts](validation.md#use-go-that-go-lean-cannot-model) it:

~~~go
f.Pattern("Number", "0b[01]+|0x[0-9a-f]+|[0-9]+", f.String("Text"))
~~~

A caret immediately after `[` negates a class over all 256 byte values.
For example, `[^0-9]` matches any byte outside the ASCII digit range.
Use `\^` for a literal caret. This rule skips line comments and leaves line
endings to a whitespace rule.

```go
f.Skip("LineComment", `//[^\r\n]*`)
```

The generated `tokens_gen.go` provides `Lex([]byte) lean.Result[[]Lexeme, build.Diagnostics]`,
`TokenKind` constants such as `TokenKindLet`, and value variants such as
`LetToken{}` and `IdentToken{Name: "x"}`. Each token exposes a `Kind()`
method. A `Lexeme` pairs a `Token` with the `Span` of the bytes it matched.
Spans are half-open byte ranges.

At each position, the scanner chooses the rule that consumes the most
bytes and uses declaration order to break ties. It stops at the first
unmatched byte and returns a diagnostic with a byte span, a message and the
code `lex.unexpected_byte`.

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `Syntax().TokenFactory(build.Types())`, `Spec(rules...)` | Build a lexer from rules in priority order. |
| `Symbol(name, literal)` | Emit a token for an exact byte sequence. |
| `Pattern(name, pattern)` | Start a token rule using the lexer’s byte-pattern syntax. |
| `String(field)` | Capture the matched text. |
| `Skip(name, pattern)` | Consume a match without emitting a token. |

The longest match wins. Rule order breaks ties.
