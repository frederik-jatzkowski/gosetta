//go:build gosetta

package parser

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Stage() gosetta.Stage {
	return gosetta.Stage{
		Name: "syntax/parser", Package: "parser", DependsOn: []string{"tokens", "syntax"},
		Builder: gosetta.NewSyntaxFactory().Parser(syntax.Spec(), "syntax"),
	}
}
