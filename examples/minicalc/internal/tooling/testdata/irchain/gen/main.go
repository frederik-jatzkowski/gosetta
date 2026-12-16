//go:build gosetta

package main

import (
	"os"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/checked"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/fromsource"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/mapped"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/spliced"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func main() {
	composer := gosetta.NewComposerFactory().Composer(".", "examples/minicalc/internal")
	const fixture = "tooling/testdata/irchain/"
	stages := append([]gosetta.Stage{tokens.Stage()}, syntax.Stages()...)
	stages = append(stages, []gosetta.Stage{
		{Name: fixture + "first", Package: "first", Builder: first.Spec(), LeanEnums: true},
		{Name: fixture + "second", Package: "second", Builder: second.Spec()},
		{Name: fixture + "fromsource", Package: "fromsource", Builder: fromsource.Spec(), DependsOn: []string{"syntax", fixture + "first"}},
		{Name: fixture + "bindings", Package: "bindings", Builder: bindings.Spec(), DependsOn: []string{fixture + "first"}},
		{Name: fixture + "annotated", Package: "annotated", Builder: annotated.Spec(), DependsOn: []string{fixture + "first", fixture + "bindings"}, LeanEnums: true},
		{Name: fixture + "checked", Package: "checked", Builder: checked.Spec(), DependsOn: []string{fixture + "annotated"}},
		{Name: fixture + "mapped", Package: "mapped", Builder: mapped.Spec(), DependsOn: []string{fixture + "annotated", fixture + "second"}},
		{Name: fixture + "spliced", Package: "spliced", Builder: spliced.Spec(), DependsOn: []string{fixture + "annotated", fixture + "second"}},
	}...)
	for _, stage := range stages {
		if err := composer.Register(stage); err != nil {
			panic(err)
		}
	}
	os.Exit(composer.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
