//go:build gosetta

package syntax

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

// Stages builds both syntax outputs from one grammar.
func Stages() []gosetta.Stage {
	const ast = "syntax"
	spec := Spec()
	return []gosetta.Stage{
		{Name: ast, Package: "syntax", Builder: gosetta.NewSyntaxFactory().AST(spec), LeanEnums: true},
		{Name: ast + "/parser", Package: "parser", Builder: gosetta.NewSyntaxFactory().Parser(spec, ast), DependsOn: []string{"tokens", ast}},
	}
}
