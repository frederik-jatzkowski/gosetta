//go:build gosetta

package main

import (
	"fmt"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"os"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func main() {
	composer := tooling.NewComposer()
	for _, stage := range []gosetta.Stage{ir.Stage(), optir.Stage()} {
		if err := composer.Register(stage); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	os.Exit(composer.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
