//go:build gosetta

package main

import (
	"fmt"
	"os"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/stages"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling"
)

func main() {
	composer := tooling.NewComposer()
	for _, stage := range stages.ProjectionStages() {
		if err := composer.Register(stage); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	os.Exit(composer.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
