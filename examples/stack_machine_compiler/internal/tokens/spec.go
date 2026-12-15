//go:build gosetta

package tokens

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TokenSpec {
	return gosetta.NewTokenSpec().
		Symbol("Add", "add").
		Symbol("Sub", "sub").
		Symbol("Eq", "eq").
		Symbol("Lt", "lt").
		Symbol("And", "and").
		Symbol("Not", "not").
		Symbol("True", "true").
		Symbol("False", "false").
		Pattern("LeadingZero", "0[0-9]+").EndPattern().
		Pattern("Int", "[0-9]+").Int64("Value").EndPattern().
		Pattern("InvalidWord", "[!-~]+").EndPattern().
		Skip("Whitespace", `[ \t\r\n]+`)
}
