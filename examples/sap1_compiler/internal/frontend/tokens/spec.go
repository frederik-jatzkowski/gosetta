//go:build gosetta

package tokens

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TokenSpec {
	f := gosetta.Syntax().TokenFactory(build.Types())
	return f.Spec(
		f.Symbol("Func", "func"),
		f.Symbol("Main", "main"),
		f.Symbol("Let", "let"),
		f.Symbol("If", "if"),
		f.Symbol("Else", "else"),
		f.Symbol("While", "while"),
		f.Symbol("Return", "return"),
		f.Symbol("Print", "print"),
		f.Symbol("True", "true"),
		f.Symbol("False", "false"),
		f.Symbol("Assign", "="),
		f.Symbol("Plus", "+"),
		f.Symbol("Minus", "-"),
		f.Symbol("Eq", "=="),
		f.Symbol("Ne", "!="),
		f.Symbol("Lt", "<"),
		f.Symbol("And", "&&"),
		f.Symbol("Not", "!"),
		f.Symbol("LParen", "("),
		f.Symbol("RParen", ")"),
		f.Symbol("LBrace", "{"),
		f.Symbol("RBrace", "}"),
		f.Symbol("Semi", ";"),
		f.Pattern("Ident", `[a-zA-Z_][a-zA-Z_0-9]*`, f.String("Name")),
		// Only convert literals with up to three significant digits. Longer
		// literals reach type checking as OversizeInt without integer conversion.
		f.Pattern("Int", `0*[0-9][0-9]?[0-9]?`, f.Int64("Value")),
		f.Pattern("OversizeInt", `[0-9]+`),
		f.Skip("LineComment", `//[^\r\n]*`),
		f.Skip("Whitespace", `[ \t\r\n]+`),
	)
}
