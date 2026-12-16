//go:build gosetta

package main

import (
	"fmt"
	"os"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling"
)

func main() {
	composer := tooling.NewComposer()
	err := composer.Register(tokens.Stage())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(composer.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
