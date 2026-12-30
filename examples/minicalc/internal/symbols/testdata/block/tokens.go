//go:build gosetta

package tokens

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the MiniCalc lexer.
func Spec() *gosetta.TokenSpec {
	f := gosetta.Syntax().TokenFactory(build.Types())
	return f.Spec(
		f.Symbol("Let", "let"),
		f.Pattern("TypeInt", "int", f.String("Name")),
		f.Pattern("Ident", "[a-zA-Z_][a-zA-Z_0-9]*", f.String("Name")),
		f.Pattern("Int", "[0-9]+", f.String("Text")),
		f.Symbol("Colon", ":"),
		f.Symbol("Assign", "="),
		f.Symbol("Semicolon", ";"),
		f.Symbol("Plus", "+"),
		f.Symbol("Star", "*"),
		f.Symbol("LParen", "("),
		f.Symbol("RParen", ")"),
		f.Symbol("Open", "{"),
		f.Symbol("Close", "}"),
		f.Symbol("IsolateOpen", "["),
		f.Symbol("IsolateClose", "]"),
		f.Symbol("Sequence", "!"),
		f.Symbol("Bar", "|"),
		f.Skip("Whitespace", `[ \t\r\n]+`),
	)
}
