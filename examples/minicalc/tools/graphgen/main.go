//go:build gosetta

package main

import (
	"fmt"
	"os"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/schema"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func main() {
	composer := tooling.NewComposer()
	stages := append([]gosetta.Stage{tokens.Stage()}, syntax.Stages()...)
	stages = append(stages, symbols.Stage(), schema.GraphStage())
	for _, stage := range stages {
		if err := composer.Register(stage); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	os.Exit(composer.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
