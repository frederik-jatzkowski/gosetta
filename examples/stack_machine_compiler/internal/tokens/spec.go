//go:build gosetta

package tokens

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TokenSpec {
	f := gosetta.Syntax().TokenFactory(build.Types())
	return f.Spec(
		f.Symbol("Add", "add"),
		f.Symbol("Sub", "sub"),
		f.Symbol("Eq", "eq"),
		f.Symbol("Lt", "lt"),
		f.Symbol("And", "and"),
		f.Symbol("Not", "not"),
		f.Symbol("True", "true"),
		f.Symbol("False", "false"),
		f.Pattern("LeadingZero", "0[0-9]+"),
		f.Pattern("Int", "[0-9]+", f.Int64("Value")),
		f.Pattern("InvalidWord", "[!-~]+"),
		f.Skip("Whitespace", `[ \t\r\n]+`),
	)
}
