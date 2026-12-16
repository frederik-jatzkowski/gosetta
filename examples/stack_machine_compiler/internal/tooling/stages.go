//go:build gosetta

package tooling

import (
	"fmt"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
	"os"
)

func Frontend() []gosetta.Stage {
	spec := syntax.Spec()
	return []gosetta.Stage{
		{Name: "tokens", Package: "tokens", Builder: tokens.Spec()},
		{Name: "syntax", Package: "syntax", Builder: gosetta.NewSyntaxFactory().AST(spec), LeanEnums: true},
		{Name: "syntax/parser", Package: "parser", Builder: gosetta.NewSyntaxFactory().Parser(spec, "syntax"), DependsOn: []string{"tokens", "syntax"}},
		{Name: "ir", Package: "ir", Builder: ir.Spec(), LeanEnums: true},
	}
}

func Run(stages []gosetta.Stage) {
	composer := gosetta.NewComposerFactory().Composer(".", "examples/stack_machine_compiler/internal")
	for _, stage := range stages {
		if err := composer.Register(stage); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	os.Exit(composer.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
