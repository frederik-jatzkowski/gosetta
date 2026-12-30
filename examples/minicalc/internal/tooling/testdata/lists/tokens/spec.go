//go:build gosetta

package tokens

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TokenSpec {
	f := gosetta.Syntax().TokenFactory(build.Types())
	return f.Spec(
		f.Symbol("Type", "type"),
		f.Symbol("Fn", "fn"),
		f.Symbol("Let", "let"),
		f.Symbol("If", "if"),
		f.Symbol("Else", "else"),
		f.Symbol("Print", "print"),
		f.Symbol("Mark", "mark"),
		f.Symbol("IntType", "int"),
		f.Pattern("Ident", "[a-zA-Z_][a-zA-Z_0-9]*", f.String("Name")),
		f.Pattern("Int", "0b[01]+|0x[0-9a-f]+|[0-9]+", f.String("Text")),
		f.Symbol("LParen", "("),
		f.Symbol("RParen", ")"),
		f.Symbol("LBrace", "{"),
		f.Symbol("RBrace", "}"),
		f.Symbol("LBracket", "["),
		f.Symbol("RBracket", "]"),
		f.Symbol("Colon", ":"),
		f.Symbol("Comma", ","),
		f.Symbol("Semicolon", ";"),
		f.Symbol("Bar", "|"),
		f.Symbol("Assign", "="),
		f.Skip("Whitespace", `[ \t\r\n]+`),
	)
}
