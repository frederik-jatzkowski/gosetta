//go:build gosetta

package tokens

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

// Spec describes the MiniCalc lexer.
func Spec() *gosetta.TokenSpec {
	return gosetta.NewTokenSpec().
		Symbol("Let", "let").
		Pattern("TypeInt", "int").String("Name").EndPattern().
		Pattern("Ident", "[a-zA-Z_][a-zA-Z_0-9]*").String("Name").EndPattern().
		Pattern("Int", "[0-9]+").Int64("Val").EndPattern().
		Symbol("Colon", ":").
		Symbol("Assign", "=").
		Symbol("Semicolon", ";").
		Symbol("Plus", "+").
		Symbol("Star", "*").
		Symbol("LParen", "(").
		Symbol("RParen", ")").
		Symbol("Open", "{").Symbol("Close", "}").Symbol("IsolateOpen", "[").Symbol("IsolateClose", "]").Symbol("Sequence", "!").Symbol("Bar", "|").Skip("Whitespace", `[ \t\r\n]+`)
}
