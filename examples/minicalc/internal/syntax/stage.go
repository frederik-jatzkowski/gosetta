//go:build gosetta

package syntax

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

// Stages builds the AST from the shared grammar.
func Stages() []gosetta.Stage {
	const ast = "syntax"
	spec := Spec()
	return []gosetta.Stage{
		{Name: ast, Package: "syntax", Builder: gosetta.NewSyntaxFactory().AST(spec)},
	}
}
